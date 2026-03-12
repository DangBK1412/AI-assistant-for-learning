import {
  createContext,
  useState,
  useContext,
  useEffect,
  type ReactNode,
} from 'react';
import { authService } from '../services/auth';
import Cookies from 'js-cookie';

/* =======================
    Types
======================= */
type User = {
  id: number;
  name: string;
  role: 'student' | 'teacher' | 'admin' | string;
};

type AuthContextType = {
  user: User | null;
  loading: boolean;
  login: (username: string, password: string) => Promise<boolean>;
  logout: () => void;
};

type AuthProviderProps = {
  children: ReactNode;
};

const AuthContext = createContext<AuthContextType | null>(null);

/* =======================
    Provider
======================= */
export const AuthProvider = ({ children }: AuthProviderProps) => {
  const [user, setUser] = useState<User | null>(null);
  const [loading, setLoading] = useState(true);

  // 1. Kiểm tra trạng thái đăng nhập khi khởi tạo App hoặc F5
  useEffect(() => {
    const initAuth = async () => {
      const token = Cookies.get('token');

      if (!token) {
        setUser(null);
        setLoading(false);
        return;
      }

      // Nếu có token, luôn gọi API để lấy thông tin User mới nhất
      try {
        const userData = await authService.getMe();
        setUser(userData);
      } catch (err) {
        console.error("Xác thực thất bại hoặc Token hết hạn");
        logout(); // Xóa cookie và đưa user về null
      } finally {
        setLoading(false);
      }
    };

    initAuth();
  }, []);

  // 2. Hàm Login
  const login = async (username: string, password: string): Promise<boolean> => {
    try {
      const { token } = await authService.login({ username, password });

      // Lưu Token vào Cookie (JS có thể truy cập nếu không có flag HttpOnly từ Backend)
      Cookies.set('token', token, {
        expires: 7,
        secure: true, 
        sameSite: 'strict'
      });

      // Lấy thông tin User sau khi có token
      const userData = await authService.getMe();
      setUser(userData);

      return true;
    } catch (error) {
      console.error('Login failed:', error);
      return false;
    }
  };

  // 3. Hàm Logout
  const logout = () => {
    Cookies.remove('token'); 
    setUser(null);
  };

  return (
    <AuthContext.Provider value={{ user, login, logout, loading }}>
      {children}
    </AuthContext.Provider>
  );
};

/* =======================
    Hook
======================= */
export const useAuth = () => {
  const context = useContext(AuthContext);
  if (!context) {
    throw new Error('useAuth must be used within an AuthProvider');
  }
  return context;
};