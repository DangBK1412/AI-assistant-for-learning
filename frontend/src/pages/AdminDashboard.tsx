import React, { useState } from 'react';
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
  GraduationCap
} from 'lucide-react';
import AIConfigModal from '../components/AIConfigModal';
import UserManagement from '../components/User/UserManagement';
import type { UserAccount } from '../components/User/UserManagement';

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
  // Quản lý View hiện tại
  const [activeView, setActiveView] = useState<'dashboard' | 'teacher_mgmt' | 'student_mgmt'>('dashboard');
  
  const [isModalOpen, setIsModalOpen] = useState(false);
  const [aiConfig, setAiConfig] = useState({
    detailLevel: 70,
    promptFrequency: 40,
    difficulty: 50
  });

  // Mock data tài khoản
  const [userList, setUserList] = useState<UserAccount[]>([
    { id: 1, full_name: 'Nguyễn Văn An', email: 'an.nv@gmail.com', role: 'student', is_active: true, last_login: '2 giờ trước' },
    { id: 2, full_name: 'Trần Thị Bình', email: 'binh.tt@gmail.com', role: 'student', is_active: false, last_login: '1 ngày trước' },
    { id: 101, full_name: 'ThS. Lê Hoàng Nam', email: 'nam.lh@academy.edu', role: 'teacher', is_active: true, last_login: 'Vừa xong' },
    { id: 102, full_name: 'TS. Phạm Minh Đức', email: 'duc.pm@academy.edu', role: 'teacher', is_active: true, last_login: '3 giờ trước' },
  ]);

  // Mock data cho báo cáo phân tích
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

  // Xử lý các hành động từ UserManagement
  const handleUserAction = (action: 'delete' | 'reset' | 'toggle_active', userId: number) => {
    const user = userList.find(u => u.id === userId);
    if (!user) return;

    if (action === 'delete') {
      if (window.confirm(`Xóa vĩnh viễn tài khoản ${user.full_name}?`)) {
        setUserList(prev => prev.filter(u => u.id !== userId));
      }
    } else if (action === 'reset') {
      // Mật khẩu mặc định theo yêu cầu: 123456
      alert(`Đã reset mật khẩu của ${user.full_name} về mặc định (123456)`);
    } else if (action === 'toggle_active') {
      setUserList(prev => prev.map(u => 
        u.id === userId ? { ...u, is_active: !u.is_active } : u
      ));
    }
  };

  const handleSaveConfig = () => {
    alert("Đã cập nhật cấu hình AI thành công!");
    setIsModalOpen(false);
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
          className={`flex items-center gap-2 px-6 py-2.5 rounded-xl font-bold transition-all ${
            activeView === 'dashboard' ? 'bg-indigo-600 text-white shadow-md' : 'text-gray-500 hover:bg-gray-50'
          }`}
        >
          <LayoutDashboard size={18} /> Tổng quan
        </button>
        <button 
          onClick={() => setActiveView('teacher_mgmt')}
          className={`flex items-center gap-2 px-6 py-2.5 rounded-xl font-bold transition-all ${
            activeView === 'teacher_mgmt' ? 'bg-indigo-600 text-white shadow-md' : 'text-gray-500 hover:bg-gray-50'
          }`}
        >
          <ShieldCheck size={18} /> Giảng viên
        </button>
        <button 
          onClick={() => setActiveView('student_mgmt')}
          className={`flex items-center gap-2 px-6 py-2.5 rounded-xl font-bold transition-all ${
            activeView === 'student_mgmt' ? 'bg-indigo-600 text-white shadow-md' : 'text-gray-500 hover:bg-gray-50'
          }`}
        >
          <GraduationCap size={18} /> Học sinh
        </button>
      </div>

      {/* Render nội dung dựa trên View hiện tại */}
      {activeView === 'dashboard' ? (
        <div className="animate-in fade-in duration-500">
          {/* Dashboard Header */}
          <div className="flex justify-between items-center mb-6">
            <h2 className="text-2xl font-bold text-gray-800">Bảng điều khiển Quản trị</h2>
            <button
              onClick={() => setIsModalOpen(true)}
              className="flex items-center gap-2 bg-indigo-600 hover:bg-indigo-700 text-white px-4 py-2 rounded-lg shadow-sm transition-all active:scale-95"
            >
              <Settings size={20} /> Cấu hình AI
            </button>
          </div>

          {/* Thống kê nhanh */}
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

          {/* Báo cáo phân tích học tập */}
          <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
            <div className="bg-white rounded-xl shadow-sm border border-gray-100 p-6 flex flex-col">
              <div className="flex items-center gap-2 mb-6">
                <TrendingDown className="text-red-500" size={20} />
                <h3 className="font-bold text-gray-800">Học sinh cần hỗ trợ (Yếu)</h3>
              </div>
              <div className="space-y-4">
                {weakStudents.map((item, idx) => (
                  <div key={idx} className="flex items-center justify-between p-4 bg-red-50 rounded-xl border border-red-100 transition-colors hover:bg-red-100">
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

            <div className="bg-white rounded-xl shadow-sm border border-gray-100 p-6 flex flex-col">
              <div className="flex items-center gap-2 mb-6">
                <AlertCircle className="text-orange-500" size={20} />
                <h3 className="font-bold text-gray-800">Chủ đề gây khó khăn nhất</h3>
              </div>
              <div className="space-y-4">
                {difficultTopics.map((item, idx) => (
                  <div key={idx} className="flex items-center justify-between p-4 bg-orange-50 rounded-xl border border-orange-100 transition-colors hover:bg-orange-100">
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
        /* Màn hình quản lý User (Giảng viên hoặc Học sinh) */
        <UserManagement 
          type={activeView === 'teacher_mgmt' ? 'teacher' : 'student'}
          data={userList.filter(u => u.role === (activeView === 'teacher_mgmt' ? 'teacher' : 'student'))}
          onAction={handleUserAction}
        />
      )}

      {/* Modal cấu hình AI */}
      <AIConfigModal
        isOpen={isModalOpen}
        onClose={() => setIsModalOpen(false)}
        config={aiConfig}
        setConfig={setAiConfig}
        onSave={handleSaveConfig}
      />
    </div>
  );
};

export default AdminDashboard;