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
  login: (
    username: string,
    password: string,
    // role?: User['role']
  ) => Promise<boolean>;
  logout: () => void;
};

type AuthProviderProps = {
  children: ReactNode;
};

/* =======================
   Context
======================= */

const AuthContext = createContext<AuthContextType | null>(null);

/* =======================
   Provider
======================= */

export const AuthProvider = ({ children }: AuthProviderProps) => {
  const [user, setUser] = useState<User | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    try {
      const savedUser = localStorage.getItem('user');

      if (savedUser && savedUser !== 'undefined') {
        const parsed = JSON.parse(savedUser);
        setUser(parsed as User);
      }
    } catch {
      localStorage.removeItem('user');
    } finally {
      setLoading(false);
    }
  }, []);

  const login = async (
    username: string,
    password: string,
    // _role: User['role'] = 'student'
  ): Promise<boolean> => {
    try {
      // CODE THẬT (khi có backend)
      const { token } = await authService.login({ username, password });

      localStorage.setItem('token', token);

      const user = await authService.getMe();

      localStorage.setItem('user', JSON.stringify(user));
      setUser(user);

      // CODE GIẢ LẬP (MOCK)
      // const mockUser: User = {
      //   id: 1,
      //   name: username,
      //   role,
      // };

      // localStorage.setItem('user', JSON.stringify(mockUser));
      // setUser(mockUser);

      return true;
    } catch (error) {
      console.error('Login failed', error);
      return false;
    }
  };

  const logout = () => {
    localStorage.removeItem('token');
    localStorage.removeItem('user');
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