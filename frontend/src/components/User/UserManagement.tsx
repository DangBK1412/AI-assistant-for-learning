import React, { useState, useMemo } from 'react';
import { Search, Trash2, RotateCcw, Ban, CheckCircle, Mail } from 'lucide-react';

/* =======================
    Types
======================= */
export type UserAccount = {
  id: number;
  full_name: string;
  email: string;
  role: 'teacher' | 'student';
  is_active: boolean;
  last_login?: string;
};

interface UserManagementProps {
  type: 'teacher' | 'student';
  data: UserAccount[];
  onAction: (action: 'delete' | 'reset' | 'toggle_active', userId: number) => void;
}

/* =======================
    Component
======================= */
const UserManagement: React.FC<UserManagementProps> = ({ type, data, onAction }) => {
  const [searchTerm, setSearchTerm] = useState('');

  const filteredData = useMemo(() => {
    return data.filter(user => 
      user.full_name.toLowerCase().includes(searchTerm.toLowerCase()) ||
      user.email.toLowerCase().includes(searchTerm.toLowerCase())
    );
  }, [searchTerm, data]);

  return (
    <div className="bg-white rounded-2xl shadow-sm border border-gray-100 flex flex-col overflow-hidden animate-in fade-in duration-500">
      {/* Search Header */}
      <div className="p-6 border-b border-gray-50 flex flex-col md:flex-row md:items-center justify-between gap-4">
        <div>
          <h3 className="text-xl font-bold text-gray-800">
            Quản lý tài khoản {type === 'teacher' ? 'Giảng viên' : 'Học sinh'}
          </h3>
          <p className="text-sm text-gray-500">Tổng cộng {filteredData.length} tài khoản</p>
        </div>
        
        <div className="relative w-full md:w-80">
          <Search className="absolute left-3 top-1/2 -translate-y-1/2 text-gray-400" size={18} />
          <input
            type="text"
            placeholder="Tìm theo tên hoặc email..."
            className="w-full pl-10 pr-4 py-2.5 bg-gray-50 border border-gray-200 rounded-xl outline-none focus:ring-2 focus:ring-indigo-500 transition-all"
            value={searchTerm}
            onChange={(e) => setSearchTerm(e.target.value)}
          />
        </div>
      </div>

      {/* Table */}
      <div className="overflow-x-auto">
        <table className="w-full text-left border-collapse">
          <thead>
            <tr className="bg-gray-50/50 text-gray-500 text-xs font-bold uppercase tracking-wider">
              <th className="px-6 py-4">Người dùng</th>
              <th className="px-6 py-4">Trạng thái</th>
              <th className="px-6 py-4">Lần đăng nhập cuối</th>
              <th className="px-6 py-4 text-center">Thao tác</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-gray-50">
            {filteredData.map((user) => (
              <tr key={user.id} className="hover:bg-gray-50/80 transition-colors group">
                <td className="px-6 py-4">
                  <div className="flex items-center gap-3">
                    <div className="w-10 h-10 rounded-full bg-indigo-100 text-indigo-600 flex items-center justify-center font-bold">
                      {user.full_name.charAt(0)}
                    </div>
                    <div>
                      <div className="font-bold text-gray-800 flex items-center gap-1.5">
                        {user.full_name}
                        {type === 'teacher' && <span className="text-[10px] bg-indigo-100 text-indigo-600 px-1.5 py-0.5 rounded uppercase">GV</span>}
                      </div>
                      <div className="text-xs text-gray-500 flex items-center gap-1">
                        <Mail size={12} /> {user.email}
                      </div>
                    </div>
                  </div>
                </td>
                <td className="px-6 py-4">
                  {user.is_active ? (
                    <span className="flex items-center gap-1 text-green-600 text-xs font-bold bg-green-50 px-2 py-1 rounded-full w-fit">
                      <CheckCircle size={14} /> Hoạt động
                    </span>
                  ) : (
                    <span className="flex items-center gap-1 text-red-600 text-xs font-bold bg-red-50 px-2 py-1 rounded-full w-fit">
                      <Ban size={14} /> Đã khóa
                    </span>
                  )}
                </td>
                <td className="px-6 py-4 text-sm text-gray-500">
                  {user.last_login || 'Chưa đăng nhập'}
                </td>
                <td className="px-6 py-4">
                  <div className="flex items-center justify-center gap-2">
                    {/* Reset Password */}
                    <button 
                      onClick={() => onAction('reset', user.id)}
                      title="Reset mật khẩu (123456)"
                      className="p-2 text-orange-500 hover:bg-orange-50 rounded-lg transition-colors"
                    >
                      <RotateCcw size={18} />
                    </button>
                    
                    {/* Toggle Access */}
                    <button 
                      onClick={() => onAction('toggle_active', user.id)}
                      title={user.is_active ? "Khóa tài khoản" : "Kích hoạt tài khoản"}
                      className={`p-2 rounded-lg transition-colors ${user.is_active ? 'text-gray-400 hover:bg-gray-100' : 'text-green-500 hover:bg-green-50'}`}
                    >
                      <Ban size={18} />
                    </button>

                    {/* Delete */}
                    <button 
                      onClick={() => onAction('delete', user.id)}
                      title="Xóa vĩnh viễn"
                      className="p-2 text-red-400 hover:bg-red-50 hover:text-red-600 rounded-lg transition-colors"
                    >
                      <Trash2 size={18} />
                    </button>
                  </div>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
        {filteredData.length === 0 && (
          <div className="py-20 text-center text-gray-400 italic">Không tìm thấy tài khoản nào khớp với từ khóa.</div>
        )}
      </div>
    </div>
  );
};

export default UserManagement;