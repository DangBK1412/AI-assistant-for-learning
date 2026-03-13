import React from 'react';
import {
  Users,
  BookOpen,
  MessageSquare,
  Activity,
} from 'lucide-react';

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
  const stats: StatItem[] = [
    {
      title: 'Học sinh',
      value: '1,245',
      icon: <Users />,
      color: 'bg-blue-500',
    },
    {
      title: 'Bài học',
      value: '86',
      icon: <BookOpen />,
      color: 'bg-green-500',
    },
    {
      title: 'Câu hỏi AI',
      value: '15.4K',
      icon: <MessageSquare />,
      color: 'bg-purple-500',
    },
    {
      title: 'Hoạt động',
      value: '+24%',
      icon: <Activity />,
      color: 'bg-orange-500',
    },
  ];

  return (
    <div className="p-8">
      <h2 className="text-2xl font-bold text-gray-800 mb-6">
        Bảng điều khiển Quản trị
      </h2>

      {/* Thống kê nhanh */}
      <div className="grid grid-cols-1 md:grid-cols-4 gap-6 mb-8">
        {stats.map((stat, index) => (
          <div
            key={index}
            className="bg-white p-6 rounded-xl shadow-sm border border-gray-100 flex items-center justify-between"
          >
            <div>
              <p className="text-sm text-gray-500 font-medium">
                {stat.title}
              </p>
              <h3 className="text-2xl font-bold text-gray-800 mt-1">
                {stat.value}
              </h3>
            </div>
            <div
              className={`p-3 rounded-lg text-white ${stat.color} bg-opacity-90`}
            >
              {stat.icon}
            </div>
          </div>
        ))}
      </div>

      {/* Hoạt động gần đây */}
      <div className="bg-white rounded-xl shadow-sm border border-gray-100 overflow-hidden">
        <div className="px-6 py-4 border-b border-gray-100 flex justify-between items-center">
          <h3 className="font-semibold text-gray-800">
            Hoạt động gần đây
          </h3>
          <button className="text-sm text-indigo-600 hover:underline">
            Xem tất cả
          </button>
        </div>

        <table className="w-full text-left text-sm text-gray-600">
          <thead className="bg-gray-50 text-xs uppercase font-medium text-gray-500">
            <tr>
              <th className="px-6 py-3">Người dùng</th>
              <th className="px-6 py-3">Hành động</th>
              <th className="px-6 py-3">Thời gian</th>
              <th className="px-6 py-3">Trạng thái</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-gray-100">
            {[1, 2, 3, 4, 5].map((item) => (
              <tr
                key={item}
                className="hover:bg-gray-50 transition"
              >
                <td className="px-6 py-4 font-medium text-gray-800">
                  Học sinh #{item}
                </td>
                <td className="px-6 py-4">
                  Đã giải bài tập Toán lớp 10
                </td>
                <td className="px-6 py-4">
                  2 phút trước
                </td>
                <td className="px-6 py-4">
                  <span className="bg-green-100 text-green-700 px-2 py-1 rounded-full text-xs font-semibold">
                    Hoàn thành
                  </span>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
};

export default AdminDashboard;