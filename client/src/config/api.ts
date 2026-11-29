import axios from "axios";

export const API_URL = (
  import.meta.env.VITE_API_URL || "http://localhost:8090"
).replace(/\/+$/, "");

export const apiClient = axios.create({
  baseURL: API_URL,
  withCredentials: true,
});
