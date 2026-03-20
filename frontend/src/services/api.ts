import axios from 'axios';
import Cookies from 'js-cookie';

const API_URL = import.meta.env.VITE_BACKEND_API_URL;

const api = axios.create({
  baseURL: API_URL,
  withCredentials: true
});

// VERIFY API ENDPOINT WITH JWT
api.interceptors.request.use((config) => {
  // const token = localStorage.getItem('token');
  const token = Cookies.get('token');
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }

  if (!(config.data instanceof FormData)) {
    config.headers['Content-Type'] = 'application/json';
  }
  
  return config;
});

export default api;