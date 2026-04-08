import React, { useState, useMemo } from 'react'; 
import { 
  Ban, 
  // CheckCircle, 
  Mail, 
  RotateCcw, 
  Search, 
  Trash2, 
  Unlock,
} from "lucide-react";

/* =======================
    Types
======================= */
export type UserAccount = {
  id: number;
  username: string;
  full_name: string;
  email: string;
  role: 'admin' | 'teacher' | 'student';
  is_active: boolean;
  created_at?: string;
  updated_at?: string;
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
    return data.filter(user => {
      const name = user.full_name?.toLowerCase() || '';
      const email = user.email?.toLowerCase() || '';
      const username = user.username?.toLowerCase() || '';
      const search = searchTerm.toLowerCase();

      return name.includes(search) || email.includes(search) || username.includes(search);
    });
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
            placeholder="Tìm tên, email hoặc username..."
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
            <tr className="bg-gray-50/50 text-gray-500 text-[11px] font-black uppercase tracking-widest">
              <th className="px-6 py-4">Người dùng</th>
              <th className="px-6 py-4">Username</th>
              {/* <th className="px-6 py-4 text-center">Trạng thái</th> */}
              <th className="px-6 py-4 text-center">Thao tác</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-gray-50">
            {filteredData.map((user) => (
              <tr key={user.id} className="hover:bg-gray-50/80 transition-colors group">
                <td className="px-6 py-4">
                  <div className="flex items-center gap-3">
                    <div className="w-10 h-10 rounded-full bg-indigo-100 text-indigo-600 flex items-center justify-center font-bold text-sm">
                      {(user.full_name || user.username || '?').charAt(0).toUpperCase()}
                    </div>
                    <div>
                      <div className="font-bold text-gray-800 flex items-center gap-1.5 leading-none">
                        {user.full_name || 'N/A'}
                        {user.role === 'teacher' && (
                          <span className="text-[9px] bg-indigo-600 text-white px-1.5 py-0.5 rounded font-black">GV</span>
                        )}
                      </div>
                      <div className="text-[11px] text-gray-400 mt-1 flex items-center gap-1">
                        <Mail size={10} /> {user.email}
                      </div>
                    </div>
                  </div>
                </td>
                <td className="px-6 py-4 text-sm font-medium text-gray-500">
                  <span className="bg-gray-100 px-2 py-1 rounded-md text-[12px]">{user.username}</span>
                </td>
                {/* <td className="px-6 py-4 text-center">
                  <div className="flex justify-center">
                    {user.is_active ? (
                      <span className="flex items-center gap-1 text-green-600 text-[11px] font-black bg-green-50 px-2.5 py-1 rounded-full border border-green-100">
                        <CheckCircle size={12} /> HOẠT ĐỘNG
                      </span>
                    ) : (
                      <span className="flex items-center gap-1 text-red-500 text-[11px] font-black bg-red-50 px-2.5 py-1 rounded-full border border-red-100">
                        <Ban size={12} /> ĐÃ KHÓA
                      </span>
                    )}
                  </div>
                </td> */}
                <td className="px-6 py-4">
                  <div className="flex items-center justify-center gap-1">
                    <button
                      onClick={() => onAction('reset', user.id)}
                      title="Reset mật khẩu"
                      className="p-2 text-gray-400 hover:text-orange-500 hover:bg-orange-50 rounded-lg transition-all"
                    >
                      <RotateCcw size={18} />
                    </button>

                    <button
                      onClick={() => onAction('toggle_active', user.id)}
                      title={user.is_active ? "Khóa tài khoản" : "Kích hoạt tài khoản"}
                      className={`p-2 rounded-lg transition-all ${
                        user.is_active 
                          ? 'text-gray-400 hover:text-red-500 hover:bg-red-50' 
                          : 'text-green-500 hover:bg-green-50 shadow-sm'
                      }`}
                    >
                      {user.is_active ? <Ban size={18} /> : <Unlock size={18} />}
                    </button>

                    <button
                      onClick={() => onAction('delete', user.id)}
                      title="Xóa vĩnh viễn"
                      className="p-2 text-gray-400 hover:text-red-600 hover:bg-red-50 rounded-lg transition-all"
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
          <div className="py-20 text-center flex flex-col items-center justify-center">
            <Search size={40} className="text-gray-200 mb-2" />
            <p className="text-gray-400 text-sm italic">Không tìm thấy tài khoản nào phù hợp.</p>
          </div>
        )}
      </div>
    </div>
  );
};

export default UserManagement;