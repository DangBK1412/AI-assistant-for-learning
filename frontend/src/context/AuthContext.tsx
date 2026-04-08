import {
  createContext,
  useState,
  useContext,
  useEffect,
  type ReactNode,
} from 'react';
import { authService } from '../services/auth';
import { academicService } from '../services/academic';

/* =======================
    Types
======================= */
type User = {
  id: number;
  name: string;
  full_name?: string;
  role: 'student' | 'teacher' | 'admin' | string;
  grade: number | null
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

  const fetchFullUserData = async () => {
    const userData = await authService.getMe();
    
    if (userData.role === 'student') {
      try {
        const studentProfile = await academicService.getStudentGrade(userData.id); 
        
        return {
          ...userData,
          grade: studentProfile.grade_level
        };
      } catch (err) {
        console.error("Không thể lấy thông tin lớp học của học sinh");
        return { ...userData, grade: null };
      }
    }
    
    return { ...userData, grade: null };
  };

  // check login event
  useEffect(() => {
    const initAuth = async () => {
      const wasLoggedIn = localStorage.getItem('math_asst_logged_in');
      
      if (wasLoggedIn !== 'true') {
        setUser(null);
        setLoading(false);
        return;
      }

      try {
        const userData = await fetchFullUserData();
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

  const login = async (username: string, password: string): Promise<boolean> => {
    try {
      await authService.login({ username, password });

      const userData = await fetchFullUserData();

      localStorage.setItem('math_asst_logged_in', 'true');
      setUser(userData);

      return true;
    } catch (error) {
      // console.error('Login failed:', error);
      return false;
    }
  };

  const logout = async () => {
    try {
      await authService.logout();
    } catch (error) {
      console.error("Logout API error");
    } finally {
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