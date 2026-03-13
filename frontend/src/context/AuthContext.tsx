import {
  createContext,
  useState,
  useContext,
  useEffect,
  type ReactNode,
} from 'react';
import { authService } from '../services/auth';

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
      const wasLoggedIn = localStorage.getItem('math_asst_logged_in');
      
      if (wasLoggedIn !== 'true') {
        setUser(null);
        setLoading(false);
        return;
      }

      try {
        const userData = await authService.getMe();
        setUser(userData);
      } catch (err) {
        // console.error("Xác thực thất bại hoặc Token hết hạn");
        // logout(); // Xóa cookie và đưa user về null
        localStorage.removeItem('math_asst_logged_in');
        setUser(null);
      } finally {
        setLoading(false);
      }
    };

    initAuth();
  }, []);

  // 2. Hàm Login
  const login = async (username: string, password: string): Promise<boolean> => {
    try {
      await authService.login({ username, password });

      // Lấy thông tin User sau khi có token
      const userData = await authService.getMe();

      localStorage.setItem('math_asst_logged_in', 'true');
      setUser(userData);

      return true;
    } catch (error) {
      // console.error('Login failed:', error);
      return false;
    }
  };

  // 3. Hàm Logout
  const logout = async () => {
    try {
      // 1. Gọi lên Backend để server xóa HttpOnly Cookie
      await authService.logout();
    } catch (error) {
      console.error("Logout API error");
    } finally {
      // 2. Luôn xóa user ở FE và chuyển về null dù API có lỗi hay không
      // Điều này đảm bảo UI sẽ quay về trang Login ngay lập tức
      localStorage.removeItem('math_asst_logged_in');
      setUser(null);
    }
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