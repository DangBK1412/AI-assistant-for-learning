import axios from "axios";
import api from "./api";

const API_URL = import.meta.env.VITE_BACKEND_API_URL;

const API_UNVERIFY = axios.create({
  baseURL: API_URL,
  headers: {
    'Content-Type': 'application/json',
  },
  withCredentials: true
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
    const response = await API_UNVERIFY.post(`/auth/login`, data);
    return response.data;
  },

  register: async (data: RegisterPayload) => {
    const response = await API_UNVERIFY.post(`/auth/register`, data);
    return response.data;
  },

  getMe: async () => {
    const res = await api.get(`auth/me`);
    return res.data;
  },

  logout: async () =>{
    return await api.post(`/auth/logout`);
  },

  getAllTeachers: async (page: number = 1, pageSize: number = 10) => {
    const res = await api.get(`/users/teachers`, {
      params: { page, pageSize }
    });
    return res.data; // Trả về { data: [...], total: 100 }
  },

  getAllStudents: async (page: number = 1, pageSize: number = 10) => {
    const res = await api.get(`/users/students`, {
      params: { page, pageSize }
    });
    return res.data;
  },
};