import React, { useState } from 'react';
import { 
  Search, 
  MessageCircle, CheckCircle2, AlertCircle,
  Eye, ChevronRight, ChevronLeft as ChevronLeftIcon,
  X
} from 'lucide-react';
import ReactMarkdown from 'react-markdown';
import remarkMath from 'remark-math';
import rehypeKatex from 'rehype-katex';

/* =======================
    Types
======================= */
type FeedbackItem = {
  id: string;
  user: string;
  type: 'up' | 'down';
  userQuestion: string;
  aiResponse: string;
  comment?: string;
  time: string;
  status: 'pending' | 'resolved';
};

const AdminFeedback: React.FC = () => {
  const [searchTerm, setSearchTerm] = useState('');
  const [selectedFeedback, setSelectedFeedback] = useState<FeedbackItem | null>(null);
//   const [currentPage, setCurrentPage] = useState(1);

  // Mock dữ liệu (Trong thực tế sẽ gọi API kèm page & search)
  const feedbacks: FeedbackItem[] = [
    {
      id: 'FB001',
      user: 'Nguyễn Văn An',
      type: 'down',
      userQuestion: 'Giải phương trình $x^2 - 5x + 6 = 0$',
      aiResponse: 'Ta có $\\Delta = (-5)^2 - 4.1.6 = 25 + 24 = 49$. Suy ra nghiệm ...',
      comment: 'AI tính nhầm $\\Delta$. $25 - 24$ phải bằng 1 chứ không phải 49.',
      time: '2026-03-20 14:30',
      status: 'pending'
    },
    // ... Thêm các item khác để test paging
  ];

  return (
    <div className="p-6 bg-gray-50 min-h-screen relative">
      {/* Header */}
      <div className="mb-6 flex flex-col md:flex-row md:items-center justify-between gap-4">
        <div>
          <h2 className="text-2xl font-bold text-gray-900">Hộp thư góp ý</h2>
          <p className="text-sm text-gray-500">Danh sách phản hồi từ người dùng về chất lượng AI</p>
        </div>
        <div className="relative">
          <Search className="absolute left-3 top-1/2 -translate-y-1/2 text-gray-400" size={16} />
          <input 
            type="text" 
            placeholder="Tìm mã số, tên..."
            className="pl-9 pr-4 py-2 border rounded-lg text-sm focus:ring-2 focus:ring-indigo-500 outline-none w-64 bg-white"
            value={searchTerm}
            onChange={(e) => setSearchTerm(e.target.value)}
          />
        </div>
      </div>

      {/* Table List View */}
      <div className="bg-white rounded-xl shadow-sm border border-gray-200 overflow-hidden">
        <table className="w-full text-left text-sm">
          <thead className="bg-gray-50 border-b border-gray-200 text-gray-600 font-semibold">
            <tr>
              <th className="px-6 py-4">Học sinh</th>
              <th className="px-6 py-4">Câu hỏi rút gọn</th>
              <th className="px-6 py-4">Đánh giá</th>
              <th className="px-6 py-4">Trạng thái</th>
              <th className="px-6 py-4 text-right">Thao tác</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-gray-100">
            {feedbacks.map((fb) => (
              <tr key={fb.id} className="hover:bg-indigo-50/30 transition-colors">
                <td className="px-6 py-4 font-medium text-gray-900">{fb.user}</td>
                <td className="px-6 py-4 text-gray-500 truncate max-w-[200px]">{fb.userQuestion}</td>
                <td className="px-6 py-4">
                  {fb.type === 'up' ? 
                    <span className="text-green-600 bg-green-50 px-2 py-1 rounded text-xs font-bold">Tốt</span> : 
                    <span className="text-red-600 bg-red-50 px-2 py-1 rounded text-xs font-bold">Lỗi AI</span>
                  }
                </td>
                <td className="px-6 py-4">
                  <span className={`text-[11px] font-bold ${fb.status === 'resolved' ? 'text-gray-400' : 'text-orange-500'}`}>
                    {fb.status === 'resolved' ? 'ĐÃ XỬ LÝ' : 'ĐANG CHỜ'}
                  </span>
                </td>
                <td className="px-6 py-4 text-right">
                  <button 
                    onClick={() => setSelectedFeedback(fb)}
                    className="p-2 hover:bg-indigo-100 text-indigo-600 rounded-lg transition-colors"
                  >
                    <Eye size={18} />
                  </button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>

        {/* Paging Control */}
        <div className="px-6 py-4 border-t border-gray-100 flex items-center justify-between bg-white">
          <span className="text-xs text-gray-500">Hiển thị 1-10 trên 120 kết quả</span>
          <div className="flex gap-2">
            <button className="p-1 border rounded hover:bg-gray-50 disabled:opacity-30"><ChevronLeftIcon size={18}/></button>
            <button className="px-3 py-1 border rounded bg-indigo-600 text-white text-xs">1</button>
            <button className="px-3 py-1 border rounded hover:bg-gray-50 text-xs text-gray-600">2</button>
            <button className="p-1 border rounded hover:bg-gray-50"><ChevronRight size={18}/></button>
          </div>
        </div>
      </div>

      {/* DETAIL MODAL (Drawer) */}
      {selectedFeedback && (
        <div className="fixed inset-0 z-50 flex justify-end">
          {/* Backdrop */}
          <div className="absolute inset-0 bg-black/30 backdrop-blur-sm" onClick={() => setSelectedFeedback(null)} />
          
          {/* Nội dung chi tiết */}
          <div className="relative w-full max-w-2xl bg-white h-screen shadow-2xl flex flex-col animate-in slide-in-from-right duration-300">
            {/* Modal Header */}
            <div className="p-6 border-b flex items-center justify-between bg-indigo-600 text-white">
              <div>
                <h3 className="text-xl font-bold">Chi tiết phản hồi</h3>
                <p className="text-xs opacity-80 uppercase tracking-widest mt-1">ID: {selectedFeedback.id}</p>
              </div>
              <button onClick={() => setSelectedFeedback(null)} className="p-2 hover:bg-white/20 rounded-full transition-all">
                <X size={24} />
              </button>
            </div>

            {/* Modal Body */}
            <div className="flex-1 overflow-y-auto p-8 space-y-8">
              {/* Thông tin học sinh */}
              <div className="flex items-center justify-between bg-gray-50 p-4 rounded-xl">
                <div className="flex items-center gap-3">
                  <div className="w-12 h-12 bg-indigo-100 rounded-full flex items-center justify-center text-indigo-600 font-bold text-lg">
                    {selectedFeedback.user.charAt(0)}
                  </div>
                  <div>
                    <h4 className="font-bold text-gray-900">{selectedFeedback.user}</h4>
                    <p className="text-xs text-gray-500">{selectedFeedback.time}</p>
                  </div>
                </div>
                <div className="text-right">
                    <span className={`block text-xs font-bold mb-1 ${selectedFeedback.type === 'up' ? 'text-green-600' : 'text-red-600'}`}>
                        {selectedFeedback.type === 'up' ? 'ĐÁNH GIÁ TỐT' : 'BÁO LỖI HỆ THỐNG'}
                    </span>
                    <p className="text-[10px] text-gray-400">Trạng thái: {selectedFeedback.status.toUpperCase()}</p>
                </div>
              </div>

              {/* So sánh Đối chiếu (Markdown hỗ trợ Latex) */}
              <div className="space-y-6">
                <section>
                  <h5 className="text-[10px] font-bold text-indigo-500 uppercase tracking-widest mb-2 flex items-center gap-2">
                    <MessageCircle size={14}/> Câu hỏi của học sinh
                  </h5>
                  <div className="prose prose-sm max-w-none p-4 bg-white border rounded-xl shadow-sm">
                    <ReactMarkdown remarkPlugins={[remarkMath]} rehypePlugins={[rehypeKatex]}>
                      {selectedFeedback.userQuestion}
                    </ReactMarkdown>
                  </div>
                </section>

                <section>
                  <h5 className="text-[10px] font-bold text-emerald-500 uppercase tracking-widest mb-2 flex items-center gap-2">
                    <CheckCircle2 size={14}/> AI Phản hồi
                  </h5>
                  <div className="prose prose-sm max-w-none p-4 bg-emerald-50/30 border border-emerald-100 rounded-xl">
                    <ReactMarkdown remarkPlugins={[remarkMath]} rehypePlugins={[rehypeKatex]}>
                      {selectedFeedback.aiResponse}
                    </ReactMarkdown>
                  </div>
                </section>

                {selectedFeedback.comment && (
                  <section>
                    <h5 className="text-[10px] font-bold text-orange-500 uppercase tracking-widest mb-2 flex items-center gap-2">
                        <AlertCircle size={14}/> Góp ý bổ sung
                    </h5>
                    <div className="p-4 bg-orange-50 border border-orange-100 rounded-xl text-orange-900 text-sm italic">
                      "{selectedFeedback.comment}"
                    </div>
                  </section>
                )}
              </div>
            </div>

            {/* Modal Footer (Action) */}
            <div className="p-6 border-t bg-gray-50 flex gap-4">
              <button 
                onClick={() => {
                   // Logic đánh dấu đã giải quyết ở đây
                   alert("Đã đánh dấu là vấn đề đã giải quyết!");
                   setSelectedFeedback(null);
                }}
                className="flex-1 bg-green-600 text-white font-bold py-3 rounded-xl hover:bg-green-700 transition-all flex items-center justify-center gap-2 shadow-lg shadow-green-200"
              >
                <CheckCircle2 size={20} /> Giải quyết xong
              </button>
              <button 
                onClick={() => setSelectedFeedback(null)}
                className="flex-1 bg-white text-gray-600 border border-gray-200 font-bold py-3 rounded-xl hover:bg-gray-50 transition-all"
              >
                Đóng lại
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
};

export default AdminFeedback;