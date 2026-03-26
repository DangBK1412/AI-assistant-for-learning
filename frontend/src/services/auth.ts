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

export interface UpdatePasswordPayload {
  old_password: string;
  new_password: string;
}

export const authService = {
  login: async (data: LoginPayload) => {
    const response = await API_UNVERIFY.post(`/auth/login`, data);
    return response.data;
  },

  getMe: async () => {
    const res = await api.get(`/auth/me`);
    return res.data;
  },

  logout: async () =>{
    return await api.post(`/auth/logout`);
  },

  getAllTeachers: async (page: number = 1, pageSize: number = 10) => {
    const res = await api.get(`/users/teachers`, {
      params: { page, pageSize }
    });
    return res.data; // return { data: [...], total: 100 }
  },

  getAllStudents: async (page: number = 1, pageSize: number = 10) => {
    const res = await api.get(`/users/students`, {
      params: { page, pageSize }
    });
    return res.data;
  },

  toggleUserActive: async (userId: number) => {
    const res = await api.patch(`/users/${userId}/toggle-active`);
    return res.data;
  },

  resetPassword: async (userId: number, newPassword: string) => {
    const res = await api.post(`/users/${userId}/reset-password`, {
      new_password: newPassword,
    });
    return res.data;
  },

  updatePassword: async (data: UpdatePasswordPayload) => {
    const res = await api.post(`/auth/update-password`, data);
    return res.data;
  },

  /**
   * Đăng ký học sinh hàng loạt bằng file CSV
   * @param file Đối tượng File từ input
   * @param classId ID của lớp học
   */
  bulkRegisterCSV: async (file: File, classId: number) => {
    const formData = new FormData();
    formData.append("file", file);
    formData.append("class_id", classId.toString());

    const response = await api.post(`/users/register-file-csv`, formData, {
      headers: {
        "Content-Type": "multipart/form-data",
      },
      responseType: "blob", // Quan trọng: Để nhận file trả về
    });
    return response.data; // Trả về một Blob
  },

  /**
   * Đăng ký học sinh hàng loạt bằng file Excel
   * @param file Đối tượng File từ input
   * @param classId ID của lớp học
   */
  bulkRegisterExcel: async (file: File, classId: number) => {
    const formData = new FormData();
    formData.append("file", file);
    formData.append("class_id", classId.toString());

    const response = await api.post(`/users/register-file-excel`, formData, {
      headers: {
        "Content-Type": "multipart/form-data",
      },
      responseType: "blob", // Quan trọng: Để nhận file trả về
    });
    return response.data; // Trả về một Blob
  },
};