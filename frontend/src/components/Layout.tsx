import React, { useEffect, useState } from 'react';
import { Outlet, Link, useNavigate, useLocation } from 'react-router-dom';
import { academicService, type Semester } from '../services/academic';
import { useAuth } from '../context/AuthContext';
import ProfileModal from './User/ProfileModal';
import {
  BookOpen,
  MessageSquare,
  LogOut,
  LayoutDashboard,
  MessageSquareQuote,
  GraduationCap,
  ChevronRight,
  User as UserIcon,
  Plus,
  Calendar,
} from 'lucide-react';
import { toast } from 'react-hot-toast';

const Layout: React.FC = () => {
  const [currentSemester, setCurrentSemester] = useState<Semester | null>(null);
  const { user, logout, loading } = useAuth();
  const navigate = useNavigate();
  const location = useLocation();
  const [isProfileOpen, setIsProfileOpen] = useState(false);
  const [isModalProfileOpen, setIsModalProfileOpen] = useState(false);

  const handleLogout = (): void => {
    logout();
    navigate('/login');
  };

  if (loading) return null;
  if (!user) return <Outlet />;

  const isStudent = user.role === 'student';

  const navItems = [
    { name: 'Học tập', path: '/lessons', icon: <BookOpen size={20} />, roles: ['teacher', 'admin'] },
    { name: 'Trợ lý AI', path: '/chat', icon: <MessageSquare size={20} />, roles: ['student', 'teacher', 'admin'] },
    { name: 'Quản trị', path: '/admin', icon: <LayoutDashboard size={20} />, roles: ['admin'] },
    { name: 'Feedback', path: '/admin/feedback', icon: <MessageSquareQuote size={20} />, roles: ['admin'] },
    { name: 'Lớp học', path: '/class', icon: <GraduationCap size={20} />, roles: ['admin', 'teacher'] },
  ];

  // Fetch học kỳ hiện tại
  useEffect(() => {
    const fetchSemester = async () => {
      try {
        const data = await academicService.getCurrentSemester();
        setCurrentSemester(data);
      } catch (error) {
        console.error("Failed to fetch semester", error);
      }
    };
    fetchSemester();
  }, []);

  // Handler tạo học kỳ mới (cho Admin)
  const handleCreateSemester = async () => {
    const name = prompt("Nhập tên học kỳ mới (VD: 2025-2026):");
    if (!name) return;

    try {
      await academicService.createSemester({
        name,
        start_date: new Date().toISOString(),
        end_date: new Date().toISOString(),
        is_active: true
      });
      toast.success("Đã tạo học kỳ mới");
      // Refresh lại data
      const data = await academicService.getCurrentSemester();
      setCurrentSemester(data);
    } catch (error) {
      toast.error("Lỗi khi tạo học kỳ");
    }
  };

  return (
    <div className="flex h-screen w-full bg-gray-50 overflow-hidden">

      {/* 1. SIDEBAR - RENDER WHEN NOT STUDENT*/}
      {!isStudent && (
        <aside className="w-64 bg-white border-r border-gray-200 flex flex-col shrink-0 z-20">
          <div className="p-6 border-b border-gray-100 flex items-center gap-2">
            <div className="w-8 h-8 bg-indigo-600 rounded-lg flex items-center justify-center text-white text-sm">
              <GraduationCap size={20} />
            </div>
            <h1 className="text-xl font-bold text-gray-900">EduAI</h1>
          </div>
          <nav className="flex-1 p-4 space-y-2 overflow-y-auto">
            {navItems.map((item) => item.roles.includes(user.role as any) && (
              <Link
                key={item.path}
                to={item.path}
                className={`flex items-center gap-3 px-4 py-3 rounded-lg transition-colors ${location.pathname === item.path ? 'bg-indigo-50 text-indigo-600' : 'text-gray-600 hover:bg-gray-100'
                  }`}
              >
                {item.icon} <span className="font-medium">{item.name}</span>
              </Link>
            ))}
          </nav>
        </aside>
      )}

      {/* 2. MAIN AREA (Topbar + Content) */}
      <div className="flex-1 flex flex-col min-w-0 w-full relative">
        <header className="h-16 bg-white border-b border-gray-200 px-6 flex items-center justify-between shrink-0 shadow-sm z-50">
          <div className="flex items-center gap-4">
            {isStudent ? (
              <div className="flex items-center gap-2">
                <div className="w-8 h-8 bg-indigo-600 rounded-lg flex items-center justify-center text-white">
                  <GraduationCap size={20} />
                </div>
                <h1 className="text-xl font-bold text-gray-900">EduAI</h1>
              </div>
            ) : (
              <span className="text-sm text-gray-400 font-medium tracking-wide uppercase">
                {location.pathname.split('/')[1] || 'Dashboard'}
              </span>
            )}

            {/* --- PHẦN HIỂN THỊ HỌC KỲ --- */}
            <div className="h-8 w-px bg-gray-200 hidden md:block" /> {/* Thanh ngăn cách dọc */}

            <div className="flex items-center gap-3">
              <div className="flex items-center gap-2 px-3 py-1.5 bg-amber-50 text-amber-700 rounded-full border border-amber-100 shadow-sm">
                <Calendar size={14} className="shrink-0" />
                <span className="text-xs font-bold whitespace-nowrap">
                  Học kỳ: {currentSemester?.name || '---'}
                </span>
              </div>

              {/* Nút thêm Semester dành riêng cho ADMIN */}
              {user.role === 'admin' && (
                <button
                  onClick={handleCreateSemester}
                  className="p-1.5 hover:bg-gray-100 rounded-full text-gray-500 hover:text-indigo-600 transition-colors border border-dashed border-gray-300"
                  title="Tạo học kỳ mới"
                >
                  <Plus size={16} />
                </button>
              )}
            </div>
          </div>

          {/* USER PROFILE DROPDOWN */}
          <div className="relative">
            <button
              onClick={() => setIsProfileOpen(!isProfileOpen)}
              className="flex items-center gap-3 hover:bg-gray-50 p-1 pr-3 rounded-full transition-all border border-transparent hover:border-gray-200"
            >
              <div className="w-9 h-9 bg-indigo-100 rounded-full flex items-center justify-center text-indigo-600 shadow-inner font-bold text-sm">
                {user.full_name?.charAt(0).toUpperCase() || user.name?.charAt(0).toUpperCase()}
              </div>
              <div className="text-left hidden sm:block">
                <p className="text-sm font-semibold text-gray-800 leading-none">{user.full_name || user.name}</p>
                <p className="text-[10px] text-gray-500 uppercase font-bold mt-1 tracking-wider">{user.role}</p>
              </div>
              <ChevronRight size={14} className={`text-gray-400 transition-transform duration-200 ${isProfileOpen ? 'rotate-90' : ''}`} />
            </button>

            {isProfileOpen && (
              <>
                <div
                  className="fixed inset-0 z-[100]"
                  onClick={() => setIsProfileOpen(false)}
                ></div>

                {/* 2. Menu Content */}
                <div className="absolute right-0 mt-2 w-64 bg-white border border-gray-200 rounded-2xl shadow-xl py-2 z-[110] animate-in fade-in zoom-in duration-150 origin-top-right">
                  <div className="px-2">
                    <button
                      onClick={() => {
                        setIsModalProfileOpen(true);
                        setIsProfileOpen(false);
                      }}
                      className="w-full flex items-center justify-between p-3 rounded-xl hover:bg-indigo-50 group transition-all border border-transparent hover:border-indigo-100 text-left"
                    >
                      <div className="flex items-center gap-3">
                        <div className="p-2 bg-indigo-100 rounded-lg text-indigo-600 group-hover:bg-white transition-colors">
                          <UserIcon size={16} />
                        </div>
                        <div>
                          <p className="text-[10px] text-indigo-500 uppercase font-bold tracking-wider">Tài khoản</p>
                          <p className="text-sm font-bold text-gray-800">Hồ sơ chi tiết</p>
                        </div>
                      </div>
                      <ChevronRight size={18} className="text-gray-300 group-hover:text-indigo-500 group-hover:translate-x-1 transition-all" />
                    </button>
                  </div>

                  <div className="h-px bg-gray-100 my-1 mx-4" />

                  <button
                    onClick={handleLogout}
                    className="w-full flex items-center gap-3 px-5 py-3 text-sm text-red-600 hover:bg-red-50 transition-colors"
                  >
                    <LogOut size={16} /> <span className="font-semibold">Đăng xuất</span>
                  </button>
                </div>
              </>
            )}
          </div>
        </header>

        {/* MAIN CONTENT */}
        <main className="flex-1 overflow-auto bg-gray-50/50">
          <div className="w-full h-full">
            <Outlet />
          </div>
        </main>
      </div>

      <ProfileModal
        isOpen={isModalProfileOpen}
        onClose={() => setIsModalProfileOpen(false)}
        user={user}
        onLogout={handleLogout}
      />
    </div>
  );
};

export default Layout;