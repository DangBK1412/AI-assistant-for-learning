import axios from "axios";
import api from "./api";

const API_URL = import.meta.env.VITE_BACKEND_API_URL || 'http://localhost:8080/api/v1';

const API_UNVERIFY = axios.create({
  baseURL: API_URL,
  headers: {
    'Content-Type': 'application/json',
  },
});

export interface LoginPayload {
  username: string;
  password: string;
}

export interface RegisterPayload {
  email: string;
  password: string;
  username: string;
}

export const authService = {
  login: async (data: LoginPayload) => {
    const response = await API_UNVERIFY.post('/auth/login', data);
    return response.data;
  },

  register: async (data: RegisterPayload) => {
    const response = await API_UNVERIFY.post('/auth/register', data);
    return response.data;
  },

  getMe: async () => {
    const token = localStorage.getItem("token");

    const res = await api.get("/me", {
      headers: {
        Authorization: `Bearer ${token}`,
      },
    });

    return res.data;
  },
};