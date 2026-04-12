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
  // 1. Lấy thông tin User cơ bản từ Auth Service (/auth/me)
  const userData = await authService.getMe();
  
  // 2. Nếu là học sinh, bổ sung thông tin học thuật
  if (userData.role === 'student') {
    try {
      // Gọi API /academic/students/:id/info mà bạn vừa gửi
      const academicInfo = await academicService.getStudentAcademicInfo(userData.id);
      
      // Khởi tạo các biến chứa thông tin chi tiết
      let className = 'N/A';
      let teacherName = 'Đang cập nhật';
      let academicYear = '2025-2026';

      // Lấy chi tiết lớp học từ class_id nhận được
      if (academicInfo.class_id) {
        const classDetails = await academicService.getClassroom(academicInfo.class_id);
        className = classDetails.class_name;
        // Nếu API Classroom của bạn sau này có thêm teacher_name, hãy gán ở đây:
        // teacherName = classDetails.teacher_name; 
      }

      // Lấy niên khóa từ học kỳ hiện tại
      try {
        const currentSemester = await academicService.getCurrentSemester();
        academicYear = currentSemester.academic_year;
      } catch (semErr) {
        console.warn("Không lấy được thông tin học kỳ");
      }

      return {
        ...userData,
        grade: academicInfo.grade_level,
        class_name: className,
        teacher_name: teacherName,
        academic_year: academicYear
      };
    } catch (err) {
      console.error("Lỗi khi đồng bộ dữ liệu học sinh:", err);
      return { ...userData, grade: null };
    }
  }
  
  // Đối với giáo viên hoặc admin, trả về userData cơ bản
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