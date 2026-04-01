import React, { useEffect, useState, useCallback } from 'react';
import {
  Users,
  BookOpen,
  MessageSquare,
  Activity,
  Settings,
  LayoutDashboard,
  ShieldCheck,
  GraduationCap,
  Loader2
} from 'lucide-react';
import AIConfigModal from '../components/AIConfigModal';
import UserManagement from '../components/User/UserManagement';
import DifficultTopicsCard from '../components/Report/DifficultTopicsCard';
import type { UserAccount } from '../components/User/UserManagement';
import { authService } from '../services/auth';

/* =======================
    Types
======================= */
type StatItem = {
  title: string;
  value: string;
  icon: React.ReactNode;
  color: string;
};

/* =======================
    Component
======================= */
const AdminDashboard: React.FC = () => {
  // 1. States Quản lý View & Chế độ
  const [activeView, setActiveView] = useState<'dashboard' | 'teacher_mgmt' | 'student_mgmt'>('dashboard');
  const [isMockMode, setIsMockMode] = useState(true);
  const [isModalOpen, setIsModalOpen] = useState(false);
  const [loading, setLoading] = useState(false);

  // 2. States Dữ liệu
  const [displayUsers, setDisplayUsers] = useState<UserAccount[]>([]);
  const [aiConfig, setAiConfig] = useState({
    detailLevel: 3,
    promptFrequency: 2,
    difficulty: 2
  });

  const [mockUserStore, setMockUserStore] = useState<UserAccount[]>([
    { id: 1, username: 'annv_std', full_name: 'Nguyễn Văn An', email: 'an.nv@gmail.com', role: 'student', is_active: true, created_at: '2026-01-15T08:00:00Z' },
    { id: 2, username: 'binhtt_std', full_name: 'Trần Thị Bình', email: 'binh.tt@gmail.com', role: 'student', is_active: false, created_at: '2026-02-10T14:30:00Z' },
    { id: 101, username: 'namlh_teacher', full_name: 'ThS. Lê Hoàng Nam', email: 'nam.lh@academy.edu', role: 'teacher', is_active: true, created_at: '2025-08-20T09:15:00Z' },
    { id: 102, username: 'ducpm_teacher', full_name: 'TS. Phạm Minh Đức', email: 'duc.pm@academy.edu', role: 'teacher', is_active: true, created_at: '2025-09-05T10:00:00Z' },
    { id: 999, username: 'admin_root', full_name: 'Quản trị viên', email: 'admin@system.com', role: 'admin', is_active: true, created_at: '2025-01-01T00:00:00Z' }
  ]);

  // 3. Logic Fetch Data (Cho Quản lý User)
  const fetchUserData = useCallback(async () => {
    if (activeView === 'dashboard') return;
    setLoading(true);
    try {
      if (isMockMode) {
        await new Promise(resolve => setTimeout(resolve, 400));
        const roleTarget = activeView === 'teacher_mgmt' ? 'teacher' : 'student';
        setDisplayUsers(mockUserStore.filter(u => u.role === roleTarget));
      } else {
        const response = activeView === 'teacher_mgmt' 
          ? await authService.getAllTeachers(1, 50) 
          : await authService.getAllStudents(1, 50);
        if (response) setDisplayUsers(response.data);
      }
    } catch (error) {
      console.error("Lỗi tải dữ liệu:", error);
      if (!isMockMode) setDisplayUsers([]);
    } finally {
      setLoading(false);
    }
  }, [activeView, isMockMode, mockUserStore]);

  useEffect(() => {
    fetchUserData();
  }, [fetchUserData]);

  const handleUserAction = async (action: 'delete' | 'reset' | 'toggle_active', userId: number) => {
    if (isMockMode) {
      if (action === 'delete') {
        if (window.confirm("Xóa tài khoản này (Chế độ Mock)?")) {
          setMockUserStore(prev => prev.filter(u => u.id !== userId));
        }
      } else if (action === 'toggle_active') {
        setMockUserStore(prev => prev.map(u => u.id === userId ? { ...u, is_active: !u.is_active } : u));
      }
      return;
    }
    // Logic API Real...
  };

  const stats: StatItem[] = [
    { title: 'Học sinh', value: '1,245', icon: <Users />, color: 'bg-blue-500' },
    { title: 'Bài học', value: '86', icon: <BookOpen />, color: 'bg-green-500' },
    { title: 'Câu hỏi AI', value: '15.4K', icon: <MessageSquare />, color: 'bg-purple-500' },
    { title: 'Hoạt động', value: '+24%', icon: <Activity />, color: 'bg-orange-500' },
  ];

  return (
    <div className="p-8 bg-gray-50 min-h-screen">
      {/* Navigation Tabs */}
      <div className="flex gap-2 mb-8 bg-white p-1.5 rounded-2xl border border-gray-100 w-fit shadow-sm">
        {(['dashboard', 'teacher_mgmt', 'student_mgmt'] as const).map((view) => (
          <button
            key={view}
            onClick={() => setActiveView(view)}
            className={`flex items-center gap-2 px-6 py-2.5 rounded-xl font-bold transition-all ${
              activeView === view ? 'bg-indigo-600 text-white shadow-md' : 'text-gray-500 hover:bg-gray-50'
            }`}
          >
            {view === 'dashboard' && <LayoutDashboard size={18} />}
            {view === 'teacher_mgmt' && <ShieldCheck size={18} />}
            {view === 'student_mgmt' && <GraduationCap size={18} />}
            {view === 'dashboard' ? 'Tổng quan' : view === 'teacher_mgmt' ? 'Giảng viên' : 'Học sinh'}
          </button>
        ))}
      </div>

      {activeView === 'dashboard' ? (
        <div className="animate-in fade-in duration-500 space-y-8">
          {/* Header */}
          <div className="flex justify-between items-center">
            <h2 className="text-2xl font-bold text-gray-800">Bảng điều khiển Quản trị</h2>
            <div className="flex items-center gap-4">
              <div className="flex items-center bg-gray-200 p-1 rounded-xl shadow-inner">
                <button onClick={() => setIsMockMode(true)} className={`px-3 py-1.5 rounded-lg text-[10px] font-black transition-all ${isMockMode ? 'bg-white text-indigo-600 shadow-sm' : 'text-gray-500'}`}>MOCK</button>
                <button onClick={() => setIsMockMode(false)} className={`px-3 py-1.5 rounded-lg text-[10px] font-black transition-all ${!isMockMode ? 'bg-white text-green-600 shadow-sm' : 'text-gray-500'}`}>REAL API</button>
              </div>
              <button onClick={() => setIsModalOpen(true)} className="flex items-center gap-2 bg-indigo-600 hover:bg-indigo-700 text-white px-4 py-2 rounded-lg shadow-sm transition-all"><Settings size={20} /> Cấu hình AI</button>
            </div>
          </div>

          {/* Stats Grid */}
          <div className="grid grid-cols-1 md:grid-cols-4 gap-6">
            {stats.map((stat, index) => (
              <div key={index} className="bg-white p-6 rounded-xl shadow-sm border border-gray-100 flex items-center justify-between hover:shadow-md transition-shadow">
                <div><p className="text-sm text-gray-500 font-medium">{stat.title}</p><h3 className="text-2xl font-bold text-gray-800 mt-1">{stat.value}</h3></div>
                <div className={`p-3 rounded-lg text-white ${stat.color} bg-opacity-90`}>{stat.icon}</div>
              </div>
            ))}
          </div>

          {/* Report Sections - Tích hợp Component mới */}
          <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
            {/* Cột 1: Thống kê toàn hệ thống */}
            <DifficultTopicsCard mode="global" title="Top 10 Chủ đề khó (Toàn hệ thống)" />
            
            {/* Cột 2: Thống kê theo Khối */}
            <DifficultTopicsCard mode="grade" filterId={6} title="Chủ đề gây khó khăn - Khối 6" />
            <DifficultTopicsCard mode="grade" filterId={7} title="Chủ đề gây khó khăn - Khối 7" />
            <DifficultTopicsCard mode="grade" filterId={8} title="Chủ đề gây khó khăn - Khối 8" />
            <DifficultTopicsCard mode="grade" filterId={9} title="Chủ đề gây khó khăn - Khối 9" />
          </div>
        </div>
      ) : (
        <div className="relative space-y-6">
          {loading && (
            <div className="absolute inset-0 bg-white/50 backdrop-blur-[1px] z-10 flex flex-col items-center justify-center rounded-2xl">
              <Loader2 className="w-10 h-10 text-indigo-600 animate-spin" />
              <p className="text-sm font-medium text-indigo-600 mt-2">Đang tải dữ liệu...</p>
            </div>
          )}
          <UserManagement
            type={activeView === 'teacher_mgmt' ? 'teacher' : 'student'}
            data={displayUsers}
            onAction={handleUserAction}
          />
          
          {/* Nếu là trang quản lý học sinh, hiển thị thêm thống kê theo khối lớp 12 dưới bảng */}
          {/* {activeView === 'student_mgmt' && (
            <div className="grid grid-cols-1 lg:grid-cols-2 gap-6 mt-8">
               <DifficultTopicsCard mode="grade" filterId={12} title="Phân tích khó khăn - Khối 12" />
               <DifficultTopicsCard mode="class" filterId={1} title="Phân tích khó khăn - Lớp Chọn" />
            </div>
          )} */}
        </div>
      )}

      <AIConfigModal
        isOpen={isModalOpen}
        onClose={() => setIsModalOpen(false)}
        config={aiConfig}
        setConfig={setAiConfig}
        onSave={() => { alert("Cập nhật thành công!"); setIsModalOpen(false); }}
      />
    </div>
  );
};

export default AdminDashboard;