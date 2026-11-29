package util

import (
	"context"
	"log"
	"math/rand"
	conn "nexcare/backend/config"

	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

func GenerateOTP() string {
	//generate a random 6 digit OTP
	return strconv.Itoa(rand.Intn(900000) + 100000)
}

func StoreRedisOTP(user_id string, otp string) error {
	// store the actual OTP with username
	err := conn.RedisClient.Set(context.Background(), user_id, otp, time.Minute*5).Err()
	if err != nil {
		log.Println("Couldn't Store the OTP:", err)
		return err
	}

	redis_OTP, err := conn.RedisClient.Get(context.Background(), user_id).Result()
	if err != nil {
		log.Println("Couldn't verify stored OTP:", err)
		return err
	}
	log.Println("OTP stored in Redis successfully--->" + redis_OTP)
	return nil
}

func VerifyOTP(user_id string, otp string) bool {
	// verify OTP
	redis_OTP, err := conn.RedisClient.Get(context.Background(), user_id).Result()
	if err == redis.Nil {
		log.Println("User_id not found!!")
		return false
	}
	if err != nil {
		log.Println("OTP Expired/ Not Found")
		return false
	}

	if otp == redis_OTP {
		if delErr := conn.RedisClient.Del(context.Background(), user_id).Err(); delErr != nil {
			log.Println("Failed to delete used OTP:", delErr)
		}
		log.Printf("OTP Verified")
		return true
	}
	return false
}

func Create_Send_OTP(email_id string, ctx *gin.Context) {
	// generate OTP
	actualOTP := GenerateOTP()
	// store OTP in Redis
	if err := StoreRedisOTP(email_id, actualOTP); err != nil {
		ctx.IndentedJSON(500, gin.H{"Message": "Failed to store OTP", "success": false})
		return
	}

	// send the OTP by email
	if err := SendEmail(email_id, actualOTP); err != nil {
		ctx.IndentedJSON(500, gin.H{"Message": err.Error(), "success": false})
		return
	}

	ctx.IndentedJSON(200, gin.H{"Message": "OTP sent successfully", "success": true})
}
