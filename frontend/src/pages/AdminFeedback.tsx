import React, { useEffect, useState } from 'react';
import { 
  Search, 
  MessageCircle, CheckCircle2, AlertCircle,
  Eye, ChevronRight, ChevronLeft as ChevronLeftIcon,
  X, Loader2
} from 'lucide-react';
import ReactMarkdown from 'react-markdown';
import remarkMath from 'remark-math';
import rehypeKatex from 'rehype-katex';
import { feedbackService, type AIFeedback } from '../services/ai_feedback';

const AdminFeedback: React.FC = () => {
  const [searchTerm, setSearchTerm] = useState('');
  const [selectedFeedback, setSelectedFeedback] = useState<AIFeedback | null>(null);
  const [feedbacks, setFeedbacks] = useState<AIFeedback[]>([]);
  const [loading, setLoading] = useState(false);

  // Pagination State
  const [currentPage, setCurrentPage] = useState(1);
  const [pageSize] = useState(10);
  const [totalItems, setTotalItems] = useState(0);

  // 1. Fetch dữ liệu từ API
  const fetchFeedbacks = async () => {
    setLoading(true);
    try {
      // Backend của bạn hỗ trợ lọc theo status, ở đây mặc định lấy tất cả hoặc filter theo search nếu cần
      const response = await feedbackService.getAllFeedbacks(currentPage, pageSize);
      setFeedbacks(response.data);
      setTotalItems(response.pagination.total);
    } catch (error) {
      console.error("Lỗi khi fetch feedback:", error);
      // Nếu lỗi API, có thể dùng mockData ở đây để UI không trống
      setFeedbacks(mockData as any); 
      setTotalItems(mockData.length);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchFeedbacks();
  }, [currentPage]);

  // 2. Xử lý cập nhật trạng thái feedback (Resolve)
  const handleResolve = async (id: number) => {
    try {
      await feedbackService.reviewFeedback(id, {
        review_status: 'applied',
        reviewer_note: 'Đã xác nhận lỗi và cập nhật dữ liệu huấn luyện.'
      });
      alert("Đã cập nhật trạng thái thành công!");
      setSelectedFeedback(null);
      fetchFeedbacks(); 
    } catch (error) {
      alert("Lỗi khi cập nhật trạng thái feedback.");
    }
  };

  // Hàm helper để render status badge
  const renderStatus = (status: string) => {
    const isResolved = status === 'applied' || status === 'reviewed';
    return (
      <span className={`text-[11px] font-bold ${isResolved ? 'text-gray-400' : 'text-orange-500'}`}>
        {isResolved ? 'ĐÃ XỬ LÝ' : 'ĐANG CHỜ'}
      </span>
    );
  };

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
        {loading ? (
          <div className="flex flex-col items-center justify-center py-20">
            <Loader2 className="animate-spin text-indigo-600 mb-2" size={32} />
            <p className="text-gray-500 text-sm">Đang tải dữ liệu...</p>
          </div>
        ) : (
          <table className="w-full text-left text-sm">
            <thead className="bg-gray-50 border-b border-gray-200 text-gray-600 font-semibold">
              <tr>
                <th className="px-6 py-4">Học sinh</th>
                <th className="px-6 py-4">Loại phản hồi</th>
                <th className="px-6 py-4">Đánh giá</th>
                <th className="px-6 py-4">Trạng thái</th>
                <th className="px-6 py-4 text-right">Thao tác</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-gray-100">
              {feedbacks.map((fb) => (
                <tr key={fb.id} className="hover:bg-indigo-50/30 transition-colors">
                  <td className="px-6 py-4 font-medium text-gray-900">
                    {/* Giả định model User có trường full_name hoặc name */}
                    {(fb as any).user?.full_name || (fb as any).user?.username || "Ẩn danh"}
                  </td>
                  <td className="px-6 py-4 text-gray-500 capitalize">
                    {fb.feedback_category.replace('_', ' ')}
                  </td>
                  <td className="px-6 py-4">
                    {fb.rating >= 4 ? 
                      <span className="text-green-600 bg-green-50 px-2 py-1 rounded text-xs font-bold">Tốt ({fb.rating}⭐)</span> : 
                      <span className="text-red-600 bg-red-50 px-2 py-1 rounded text-xs font-bold">Cần cải thiện ({fb.rating}⭐)</span>
                    }
                  </td>
                  <td className="px-6 py-4">
                    {renderStatus(fb.review_status)}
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
        )}

        {/* Paging Control */}
        <div className="px-6 py-4 border-t border-gray-100 flex items-center justify-between bg-white">
          <span className="text-xs text-gray-500">
            Hiển thị {(currentPage - 1) * pageSize + 1} - {Math.min(currentPage * pageSize, totalItems)} trên {totalItems} kết quả
          </span>
          <div className="flex gap-2">
            <button 
              disabled={currentPage === 1}
              onClick={() => setCurrentPage(p => p - 1)}
              className="p-1 border rounded hover:bg-gray-50 disabled:opacity-30"
            >
              <ChevronLeftIcon size={18}/>
            </button>
            <button className="px-3 py-1 border rounded bg-indigo-600 text-white text-xs">{currentPage}</button>
            <button 
              disabled={currentPage * pageSize >= totalItems}
              onClick={() => setCurrentPage(p => p + 1)}
              className="p-1 border rounded hover:bg-gray-50 disabled:opacity-30"
            >
              <ChevronRight size={18}/>
            </button>
          </div>
        </div>
      </div>

      {/* DETAIL MODAL (Drawer) */}
      {selectedFeedback && (
        <div className="fixed inset-0 z-50 flex justify-end">
          <div className="absolute inset-0 bg-black/30 backdrop-blur-sm" onClick={() => setSelectedFeedback(null)} />
          
          <div className="relative w-full max-w-2xl bg-white h-screen shadow-2xl flex flex-col animate-in slide-in-from-right duration-300">
            {/* Modal Header */}
            <div className="p-6 border-b flex items-center justify-between bg-indigo-600 text-white">
              <div>
                <h3 className="text-xl font-bold">Chi tiết phản hồi</h3>
                <p className="text-xs opacity-80 uppercase tracking-widest mt-1">ID Feedback: {selectedFeedback.id}</p>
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
                    {((selectedFeedback as any).user?.full_name?.charAt(0) || "U")}
                  </div>
                  <div>
                    <h4 className="font-bold text-gray-900">{(selectedFeedback as any).user?.full_name || "Ẩn danh"}</h4>
                    <p className="text-xs text-gray-500">{new Date(selectedFeedback.created_at).toLocaleString('vi-VN')}</p>
                  </div>
                </div>
                <div className="text-right">
                    <span className={`block text-xs font-bold mb-1 ${selectedFeedback.rating >= 4 ? 'text-green-600' : 'text-red-600'}`}>
                        {selectedFeedback.rating >= 4 ? 'ĐÁNH GIÁ TỐT' : 'BÁO LỖI HỆ THỐNG'}
                    </span>
                    <p className="text-[10px] text-gray-400">STATUS: {selectedFeedback.review_status.toUpperCase()}</p>
                </div>
              </div>

              {/* So sánh Đối chiếu (Markdown hỗ trợ Latex) */}
              <div className="space-y-6">
                <section>
                  <h5 className="text-[10px] font-bold text-indigo-500 uppercase tracking-widest mb-2 flex items-center gap-2">
                    <MessageCircle size={14}/> Nội dung tin nhắn
                  </h5>
                  <div className="prose prose-sm max-w-none p-4 bg-white border rounded-xl shadow-sm">
                    {/* Ở đây ta render nội dung tin nhắn mà AI đã phản hồi */}
                    <ReactMarkdown remarkPlugins={[remarkMath]} rehypePlugins={[rehypeKatex]}>
                      {(selectedFeedback as any).message?.content || "Không tìm thấy nội dung tin nhắn liên quan."}
                    </ReactMarkdown>
                  </div>
                </section>

                {selectedFeedback.comment && (
                  <section>
                    <h5 className="text-[10px] font-bold text-orange-500 uppercase tracking-widest mb-2 flex items-center gap-2">
                        <AlertCircle size={14}/> Góp ý bổ sung từ người dùng
                    </h5>
                    <div className="p-4 bg-orange-50 border border-orange-100 rounded-xl text-orange-900 text-sm italic">
                      "{selectedFeedback.comment}"
                    </div>
                  </section>
                )}
                
                {selectedFeedback.reviewer_note && (
                  <section>
                    <h5 className="text-[10px] font-bold text-gray-500 uppercase tracking-widest mb-2 flex items-center gap-2">
                        Ghi chú của quản trị viên
                    </h5>
                    <div className="p-4 bg-gray-100 border border-gray-200 rounded-xl text-gray-600 text-sm">
                      {selectedFeedback.reviewer_note}
                    </div>
                  </section>
                )}
              </div>
            </div>

            {/* Modal Footer */}
            <div className="p-6 border-t bg-gray-50 flex gap-4">
              {selectedFeedback.review_status === 'pending' && (
                <button 
                  onClick={() => handleResolve(selectedFeedback.id)}
                  className="flex-1 bg-green-600 text-white font-bold py-3 rounded-xl hover:bg-green-700 transition-all flex items-center justify-center gap-2 shadow-lg shadow-green-200"
                >
                  <CheckCircle2 size={20} /> Xác nhận đã xử lý
                </button>
              )}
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

// Mock data dự phòng khi backend không phản hồi hoặc đang dev
const mockData = [
  {
    id: 1,
    feedback_category: 'inaccurate',
    rating: 1,
    comment: 'AI tính Delta sai, 25-24 phải bằng 1.',
    review_status: 'pending',
    created_at: '2026-03-30T14:30:00Z',
    user: { full_name: 'Nguyễn Văn An' },
    message: { content: 'Giải phương trình $x^2 - 5x + 6 = 0$. AI trả lời: $\\Delta = 49$.' }
  }
];

export default AdminFeedback;