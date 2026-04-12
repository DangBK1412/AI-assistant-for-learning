import React from 'react';
import { X, Mail, Shield, GraduationCap, Calendar, Lock, LogOut } from 'lucide-react';

interface ProfileModalProps {
  isOpen: boolean;
  onClose: () => void;
  user: any;
  onLogout: () => void;
}

const ProfileModal: React.FC<ProfileModalProps> = ({ isOpen, onClose, user, onLogout }) => {
  if (!isOpen) return null;

  const getInitials = (name: string) => {
    if (!name) return '?';
    const parts = name.trim().split(' ');
    return parts[parts.length - 1].charAt(0).toUpperCase();
  };

  return (
    <div className="fixed inset-0 z-[100] flex items-center justify-center p-4">
      <div className="absolute inset-0 bg-black/40 backdrop-blur-sm" onClick={onClose}></div>
      <div className="relative bg-white w-full max-w-md rounded-2xl shadow-2xl overflow-hidden animate-in fade-in zoom-in duration-200">
        <div className="h-24 bg-gradient-to-r from-indigo-500 to-purple-600"></div>
        <button onClick={onClose} className="absolute top-4 right-4 p-2 bg-black/20 hover:bg-black/40 text-white rounded-full transition-colors">
          <X size={20} />
        </button>

        <div className="px-6 pb-8">
          <div className="relative -mt-12 mb-4 flex justify-center">
            <div className="w-24 h-24 bg-white p-1.5 rounded-full shadow-lg">
              <div className="w-full h-full bg-indigo-100 rounded-full flex items-center justify-center text-3xl font-bold text-indigo-600 border-2 border-indigo-50">
                {getInitials(user.full_name || user.name)}
              </div>
            </div>
          </div>

          <div className="text-center mb-6">
            <h2 className="text-2xl font-bold text-gray-900">{user.full_name || user.name}</h2>
            <p className="text-sm font-medium text-indigo-600 uppercase tracking-widest">{user.role}</p>
          </div>

          <div className="space-y-4">
            <div className="flex items-center gap-3 p-3 bg-gray-50 rounded-xl">
              <Mail className="text-gray-400" size={18} />
              <div>
                <p className="text-[10px] text-gray-400 uppercase font-bold">Email</p>
                <p className="text-sm text-gray-700">{user.email || 'Chưa cập nhật'}</p>
              </div>
            </div>

            {user.role === 'student' && (
              <>
                <div className="grid grid-cols-2 gap-4">
                  <div className="flex items-center gap-3 p-3 bg-gray-50 rounded-xl">
                    <GraduationCap className="text-gray-400" size={18} />
                    <div>
                      <p className="text-[10px] text-gray-400 uppercase font-bold">Lớp</p>
                      <p className="text-sm text-gray-700 font-bold">{user.class_name || 'N/A'}</p>
                    </div>
                  </div>
                  <div className="flex items-center gap-3 p-3 bg-gray-50 rounded-xl">
                    <Calendar className="text-gray-400" size={18} />
                    <div>
                      <p className="text-[10px] text-gray-400 uppercase font-bold">Niên khóa</p>
                      <p className="text-sm text-gray-700">{user.academic_year || '2025-2026'}</p>
                    </div>
                  </div>
                </div>
                <div className="flex items-center gap-3 p-3 bg-gray-50 rounded-xl">
                  <Shield className="text-gray-400" size={18} />
                  <div>
                    <p className="text-[10px] text-gray-400 uppercase font-bold">Giáo viên phụ trách</p>
                    <p className="text-sm text-gray-700">{user.teacher_name || 'Đang cập nhật'}</p>
                  </div>
                </div>
              </>
            )}
          </div>

          <div className="mt-8 grid grid-cols-2 gap-3">
            <button className="flex items-center justify-center gap-2 px-4 py-2.5 border border-gray-200 text-gray-700 rounded-xl text-sm font-bold hover:bg-gray-50 transition-colors">
              <Lock size={16} /> Đổi mật khẩu
            </button>
            <button onClick={onLogout} className="flex items-center justify-center gap-2 px-4 py-2.5 bg-red-50 text-red-600 rounded-xl text-sm font-bold hover:bg-red-100 transition-colors">
              <LogOut size={16} /> Đăng xuất
            </button>
          </div>
        </div>
      </div>
    </div>
  );
};

export default ProfileModal;