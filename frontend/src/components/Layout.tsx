import React from 'react';
import { Outlet, Link, useNavigate, useLocation } from 'react-router-dom';
import { useAuth } from '../context/AuthContext';
import {
  BookOpen,
  MessageSquare,
  LogOut,
  LayoutDashboard,
  User as UserIcon,
  MessageSquareQuote,
  GraduationCap,
} from 'lucide-react';

/* =======================
   Types
======================= */

type Role = 'student' | 'teacher' | 'admin';

type NavItem = {
  name: string;
  path: string;
  icon: React.ReactNode;
  roles: Role[];
};

/* =======================
   Component
======================= */

const Layout: React.FC = () => {
  const { user, logout, loading } = useAuth();
  const navigate = useNavigate();
  const location = useLocation();

  const handleLogout = (): void => {
    logout();
    navigate('/login');
  };

  // Not login → render outlet (login / public routes)
  if (loading) return null;
  if (!user) return <Outlet />;

  const navItems: NavItem[] = [
    {
      name: 'Học tập',
      path: '/lessons',
      icon: <BookOpen size={20} />,
      roles: ['student', 'teacher', 'admin'],
    },
    {
      name: 'Trợ lý AI',
      path: '/chat',
      icon: <MessageSquare size={20} />,
      roles: ['student', 'teacher', 'admin'],
    },
    {
      name: 'Quản trị',
      path: '/admin',
      icon: <LayoutDashboard size={20} />,
      roles: ['teacher', 'admin'],
    },
    {
      name: 'Feedback',
      path: '/admin/feedback',
      icon: <MessageSquareQuote size={20} />,
      roles: ['admin'],
    },
    {
      name: 'Lớp học',
      path: '/class',
      icon: <GraduationCap size={20} />,
      roles: ['admin', 'teacher'],
    },
  ];

  return (
    <div className="flex h-screen bg-gray-50">
      {/* Sidebar */}
      <aside className="w-64 bg-white border-r border-gray-200 flex flex-col">
        <div className="p-6 border-b border-gray-100">
          <h1 className="text-2xl font-bold text-indigo-600">EduAI</h1>
        </div>

        <nav className="flex-1 p-4 space-y-2">
          {navItems.map(
            (item) =>
              item.roles.includes(user.role as Role) && (
                <Link
                  key={item.path}
                  to={item.path}
                  className={`flex items-center gap-3 px-4 py-3 rounded-lg transition-colors ${
                    location.pathname === item.path
                      ? 'bg-indigo-50 text-indigo-600'
                      : 'text-gray-600 hover:bg-gray-100'
                  }`}
                >
                  {item.icon}
                  <span className="font-medium">{item.name}</span>
                </Link>
              )
          )}
        </nav>

        <div className="p-4 border-t border-gray-100">
          <div className="flex items-center gap-3 px-4 py-3 mb-2">
            <div className="w-8 h-8 bg-indigo-100 rounded-full flex items-center justify-center text-indigo-600">
              <UserIcon size={16} />
            </div>
            <div>
              <p className="text-sm font-medium">{user.name}</p>
              <p className="text-xs text-gray-500 capitalize">{user.role}</p>
            </div>
          </div>

          <button
            onClick={handleLogout}
            className="flex items-center gap-3 px-4 py-2 w-full text-red-500 hover:bg-red-50 rounded-lg transition-colors"
          >
            <LogOut size={20} />
            <span>Đăng xuất</span>
          </button>
        </div>
      </aside>

      {/* Main Content */}
      <main className="flex-1 overflow-auto">
        <Outlet />
      </main>
    </div>
  );
};

export default Layout;