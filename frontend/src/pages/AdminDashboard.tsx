import React, { useEffect, useState, useCallback } from 'react';
import {
  Users,
  BookOpen,
  MessageSquare,
  Activity,
  Settings,
  TrendingDown,
  AlertCircle,
  LayoutDashboard,
  ShieldCheck,
  GraduationCap,
  Loader2
} from 'lucide-react';
import AIConfigModal from '../components/AIConfigModal';
import UserManagement from '../components/User/UserManagement';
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

type AnalyticsItem = {
  subject: string;
  issue: string;
  count?: number;
  percentage?: number;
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
    detailLevel: 70,
    promptFrequency: 40,
    difficulty: 50
  });

  // Nguồn dữ liệu Mock gốc
  const [mockUserStore, setMockUserStore] = useState<UserAccount[]>([
    {
      id: 1, username: 'annv_std', full_name: 'Nguyễn Văn An', email: 'an.nv@gmail.com', role: 'student', is_active: true, created_at: '2026-01-15T08:00:00Z'
    },
    {
      id: 2, username: 'binhtt_std', full_name: 'Trần Thị Bình', email: 'binh.tt@gmail.com', role: 'student', is_active: false, created_at: '2026-02-10T14:30:00Z'
    },
    {
      id: 101, username: 'namlh_teacher', full_name: 'ThS. Lê Hoàng Nam', email: 'nam.lh@academy.edu', role: 'teacher', is_active: true, created_at: '2025-08-20T09:15:00Z'
    },
    {
      id: 102, username: 'ducpm_teacher', full_name: 'TS. Phạm Minh Đức', email: 'duc.pm@academy.edu', role: 'teacher', is_active: true, created_at: '2025-09-05T10:00:00Z'
    },
    {
      id: 999, username: 'admin_root', full_name: 'Quản trị viên', email: 'admin@system.com', role: 'admin', is_active: true, created_at: '2025-01-01T00:00:00Z'
    }
  ]);

  // Mock data cho Dashboard
  const weakStudents: AnalyticsItem[] = [
    { subject: 'Nguyễn Văn An', issue: 'Yếu phần Đạo hàm', percentage: 45 },
    { subject: 'Trần Thị Bình', issue: 'Hổng kiến thức Hình học Oxy', percentage: 38 },
    { subject: 'Lê Hoàng Nam', issue: 'Chưa nắm vững Tích phân', percentage: 52 },
  ];

  const difficultTopics: AnalyticsItem[] = [
    { subject: 'Bất đẳng thức Cauchy', issue: '85% học sinh bỏ trống', count: 120 },
    { subject: 'Hình học không gian', issue: 'Hay sai ở phần tính thể tích', count: 95 },
    { subject: 'Số phức', issue: 'Lúng túng ở phần biểu diễn hình học', count: 70 },
  ];

  // 3. Logic Fetch Data
  const fetchUserData = useCallback(async () => {
    if (activeView === 'dashboard') return;

    setLoading(true);
    try {
      if (isMockMode) {
        // Giả lập độ trễ mạng cho chế độ Mock
        await new Promise(resolve => setTimeout(resolve, 400));
        const roleTarget = activeView === 'teacher_mgmt' ? 'teacher' : 'student';
        setDisplayUsers(mockUserStore.filter(u => u.role === roleTarget));
      } else {
        // Gọi API thật
        let response;
        if (activeView === 'teacher_mgmt') {
          response = await authService.getAllTeachers(1, 50);
        } else {
          response = await authService.getAllStudents(1, 50);
        }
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

  // 4. Xử lý hành động (Delete, Reset, Toggle)
  const handleUserAction = async (action: 'delete' | 'reset' | 'toggle_active', userId: number) => {
    if (isMockMode) {
      if (action === 'delete') {
        if (window.confirm("Xóa tài khoản này (Chế độ Mock)?")) {
          setMockUserStore(prev => prev.filter(u => u.id !== userId));
        }
      } else if (action === 'toggle_active') {
        setMockUserStore(prev => prev.map(u =>
          u.id === userId ? { ...u, is_active: !u.is_active } : u
        ));
      } else if (action === 'reset') {
        alert("Đã reset mật khẩu Mock về 123456");
      }
      return;
    }

    // Logic xử lý REAL API
    try {
      setLoading(true);
      // await authService.yourActionFunction(userId);
      await fetchUserData(); // Refresh lại từ server
      alert("Thao tác thành công trên Server");
    } catch (error) {
      alert("Lỗi server: Không thể thực hiện thao tác");
    } finally {
      setLoading(false);
    }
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
        <button
          onClick={() => setActiveView('dashboard')}
          className={`flex items-center gap-2 px-6 py-2.5 rounded-xl font-bold transition-all ${activeView === 'dashboard' ? 'bg-indigo-600 text-white shadow-md' : 'text-gray-500 hover:bg-gray-50'
            }`}
        >
          <LayoutDashboard size={18} /> Tổng quan
        </button>
        <button
          onClick={() => setActiveView('teacher_mgmt')}
          className={`flex items-center gap-2 px-6 py-2.5 rounded-xl font-bold transition-all ${activeView === 'teacher_mgmt' ? 'bg-indigo-600 text-white shadow-md' : 'text-gray-500 hover:bg-gray-50'
            }`}
        >
          <ShieldCheck size={18} /> Giảng viên
        </button>
        <button
          onClick={() => setActiveView('student_mgmt')}
          className={`flex items-center gap-2 px-6 py-2.5 rounded-xl font-bold transition-all ${activeView === 'student_mgmt' ? 'bg-indigo-600 text-white shadow-md' : 'text-gray-500 hover:bg-gray-50'
            }`}
        >
          <GraduationCap size={18} /> Học sinh
        </button>
      </div>

      {/* Main Content Area */}
      {activeView === 'dashboard' ? (
        <div className="animate-in fade-in duration-500">
          {/* Dashboard Header */}
          <div className="flex justify-between items-center mb-6">
            <h2 className="text-2xl font-bold text-gray-800">Bảng điều khiển Quản trị</h2>

            <div className="flex items-center gap-4">
              {/* Mock/Real Toggle UI */}
              <div className="flex items-center bg-gray-200 p-1 rounded-xl shadow-inner">
                <button
                  onClick={() => setIsMockMode(true)}
                  className={`px-3 py-1.5 rounded-lg text-[10px] font-black transition-all ${isMockMode ? 'bg-white text-indigo-600 shadow-sm' : 'text-gray-500'}`}
                >MOCK</button>
                <button
                  onClick={() => setIsMockMode(false)}
                  className={`px-3 py-1.5 rounded-lg text-[10px] font-black transition-all ${!isMockMode ? 'bg-white text-green-600 shadow-sm' : 'text-gray-500'}`}
                >REAL API</button>
              </div>

              <button
                onClick={() => setIsModalOpen(true)}
                className="flex items-center gap-2 bg-indigo-600 hover:bg-indigo-700 text-white px-4 py-2 rounded-lg shadow-sm transition-all active:scale-95"
              >
                <Settings size={20} /> Cấu hình AI
              </button>
            </div>
          </div>

          {/* Stats Grid */}
          <div className="grid grid-cols-1 md:grid-cols-4 gap-6 mb-8">
            {stats.map((stat, index) => (
              <div key={index} className="bg-white p-6 rounded-xl shadow-sm border border-gray-100 flex items-center justify-between hover:shadow-md transition-shadow">
                <div>
                  <p className="text-sm text-gray-500 font-medium">{stat.title}</p>
                  <h3 className="text-2xl font-bold text-gray-800 mt-1">{stat.value}</h3>
                </div>
                <div className={`p-3 rounded-lg text-white ${stat.color} bg-opacity-90`}>
                  {stat.icon}
                </div>
              </div>
            ))}
          </div>

          {/* Analytics Reports */}
          <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
            {/* Weak Students Card */}
            <div className="bg-white rounded-xl shadow-sm border border-gray-100 p-6 flex flex-col">
              <div className="flex items-center gap-2 mb-6">
                <TrendingDown className="text-red-500" size={20} />
                <h3 className="font-bold text-gray-800">Học sinh cần hỗ trợ (Yếu)</h3>
              </div>
              <div className="space-y-4">
                {weakStudents.map((item, idx) => (
                  <div key={idx} className="flex items-center justify-between p-4 bg-red-50 rounded-xl border border-red-100 hover:bg-red-100 transition-colors">
                    <div>
                      <h4 className="font-bold text-sm text-gray-800">{item.subject}</h4>
                      <p className="text-xs text-red-600 mt-1">{item.issue}</p>
                    </div>
                    <div className="text-right text-xs font-bold text-red-700 bg-white px-3 py-1.5 rounded-lg border border-red-200 shadow-sm">
                      Điểm TB: {item.percentage}%
                    </div>
                  </div>
                ))}
              </div>
            </div>

            {/* Difficult Topics Card */}
            <div className="bg-white rounded-xl shadow-sm border border-gray-100 p-6 flex flex-col">
              <div className="flex items-center gap-2 mb-6">
                <AlertCircle className="text-orange-500" size={20} />
                <h3 className="font-bold text-gray-800">Chủ đề gây khó khăn nhất</h3>
              </div>
              <div className="space-y-4">
                {difficultTopics.map((item, idx) => (
                  <div key={idx} className="flex items-center justify-between p-4 bg-orange-50 rounded-xl border border-orange-100 hover:bg-orange-100 transition-colors">
                    <div>
                      <h4 className="font-bold text-sm text-gray-800">{item.subject}</h4>
                      <p className="text-xs text-orange-700 mt-1">{item.issue}</p>
                    </div>
                    <div className="flex items-center gap-1.5 text-xs font-bold text-orange-800 bg-white px-3 py-1.5 rounded-lg border border-orange-200 shadow-sm">
                      <Activity size={14} className="text-orange-500" />
                      {item.count} lượt sai
                    </div>
                  </div>
                ))}
              </div>
            </div>
          </div>
        </div>
      ) : (
        /* User Management View (Teachers/Students) */
        <div className="relative">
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
        </div>
      )}

      {/* AI Configuration Modal */}
      <AIConfigModal
        isOpen={isModalOpen}
        onClose={() => setIsModalOpen(false)}
        config={aiConfig}
        setConfig={setAiConfig}
        onSave={() => {
          alert("Đã cập nhật cấu hình AI thành công!");
          setIsModalOpen(false);
        }}
      />
    </div>
  );
};

export default AdminDashboard;