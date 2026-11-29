package middleware

import (
	"fmt"
	"log"
	"nexcare/backend/util"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// this jwt middleware will only verify the access token
func JWTAuthMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		tokenString, err := ctx.Cookie("token")
		if err != nil || tokenString == "" {
			//if the access token is missing then , it will fetch the refresh token and generate the access token
			refreshToken, err1 := ctx.Cookie("refresh_token")
			if err1 != nil || refreshToken == "" {
				//refresh token is not found .. redirect it to login
				log.Println("Refresh Token not found", err1)
				ctx.IndentedJSON(401, gin.H{"Message": "Refresh Token not found", "success": false})
				ctx.Abort()
				return
			}

			//generate the access token after verifying the signature of the refresh token.
			user_id, email, err3 := util.VerifySignature(ctx, refreshToken)
			if err3 != nil {
				ctx.IndentedJSON(401, gin.H{"Message": "Refresh_Token is incorrect", "success": false})
				ctx.Abort()
				return
			}

			//creating a new access token and proceeding the request
			access_token, err4 := util.GenerateJWT(user_id, email)
			if err4 != nil {
				ctx.IndentedJSON(500, gin.H{"Message": err4.Error(), "success": false})
				ctx.Abort()
				return
			}
			tokenString = access_token
			util.SetAuthCookie(ctx, "token", access_token, 60*15)
		}

		// tokenString,_=ctx.Cookie("token")

		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			return util.GetSecretKey(), nil
		})
		if err != nil || token == nil || !token.Valid {
			ctx.IndentedJSON(401, gin.H{"Message": "Unauthorized User", "success": false})
			ctx.Abort()
			return
		}
		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			ctx.IndentedJSON(401, gin.H{"Message": "Unauthorized User", "success": false})
			ctx.Abort()
			return
		}
		userID, ok := claims["user_id"].(string)
		email, emailOk := claims["email"].(string)
		if !ok || !emailOk || userID == "" {
			ctx.IndentedJSON(401, gin.H{"Message": "Unauthorized User", "success": false})
			ctx.Abort()
			return
		}
		ctx.Set("userID", userID)
		ctx.Set("email", email)
		ctx.Next()
	}
}
