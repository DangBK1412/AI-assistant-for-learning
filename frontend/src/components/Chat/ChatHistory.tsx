import React, { useState, useEffect, useRef, useCallback } from 'react';
import { MessageCircle, X, Loader2 } from 'lucide-react';
import { chatService, type ChatSession, type Message } from '../../services/chat';

const ChatHistory: React.FC = () => {
  // State danh sách session
  const [sessions, setSessions] = useState<ChatSession[]>([]);
  const [selectedChat, setSelectedChat] = useState<ChatSession | null>(null);
  
  // State tin nhắn chi tiết
  const [messages, setMessages] = useState<Message[]>([]);
  const [loadingHistory, setLoadingHistory] = useState(false);
  const [hasMore, setHasMore] = useState(true);
  
  // Ref để xử lý Infinite Scroll
  const scrollRef = useRef<HTMLDivElement>(null);
  const topObserverRef = useRef<HTMLDivElement>(null);

  /* =======================
     1. Lấy danh sách Session
  ======================= */
  const fetchSessions = async () => {
    try {
      const res = await chatService.getMySessions(1, 20);
      setSessions(res.data);
    } catch (error) {
      console.error("Lỗi fetch sessions:", error);
      // Giữ mock data nếu lỗi API (theo yêu cầu không xóa mock)
      setSessions(mockSessions);
    }
  };

  useEffect(() => {
    fetchSessions();
  }, []);

  const handleSelectChat = async (session: ChatSession) => {
    setSelectedChat(session);
    setMessages([]);
    setHasMore(true);
    setLoadingHistory(true);
    
    try {
      const res = await chatService.getChatHistory(session.id);
      // API trả về DESC (mới -> cũ), ta reverse lại để hiển thị xuôi
      setMessages(res.data.reverse());
      setHasMore(res.has_more);
    } catch (error) {
      console.error("Lỗi fetch messages:", error);
      // Fallback tới dữ liệu tin nhắn mock nếu có
      const foundMock = mockSessions.find(s => s.id === session.id);
      if (foundMock) setMessages(foundMock.messages as any);
    } finally {
      setLoadingHistory(false);
    }
  };

  const loadMoreMessages = useCallback(async () => {
    if (!selectedChat || !hasMore || loadingHistory) return;

    const oldestMessageId = messages[0]?.id; // ID tin nhắn trên cùng hiện tại
    if (!oldestMessageId) return;

    setLoadingHistory(true);
    // Lưu lại chiều cao trước khi load
    const previousScrollHeight = scrollRef.current?.scrollHeight || 0;

    try {
      const res = await chatService.getChatHistory(selectedChat.id, oldestMessageId);
      if (res.data.length > 0) {
        // Nối tin nhắn cũ vào đầu mảng (vẫn phải reverse vì API trả về DESC)
        setMessages(prev => [...res.data.reverse(), ...prev]);
        setHasMore(res.has_more);

        // Sau khi DOM update, điều chỉnh scroll để không bị nhảy
        setTimeout(() => {
          if (scrollRef.current) {
            scrollRef.current.scrollTop = scrollRef.current.scrollHeight - previousScrollHeight;
          }
        }, 0);
      } else {
        setHasMore(false);
      }
    } catch (error) {
      setHasMore(false);
    } finally {
      setLoadingHistory(false);
    }
  }, [selectedChat, hasMore, loadingHistory, messages]);

  // Observer để phát hiện khi người dùng cuộn tới đỉnh Modal
  useEffect(() => {
    const observer = new IntersectionObserver(
      entries => {
        if (entries[0].isIntersecting && hasMore) {
          loadMoreMessages();
        }
      },
      { threshold: 0.5 }
    );

    if (topObserverRef.current) observer.observe(topObserverRef.current);
    return () => observer.disconnect();
  }, [loadMoreMessages, hasMore]);

  return (
    <div className="bg-white p-6 rounded-xl border border-gray-100 h-full">
      <h3 className="font-bold mb-4 flex items-center gap-2">
        <MessageCircle size={18} className="text-indigo-600"/> Lịch sử hội thoại
      </h3>
      
      <div className="space-y-3 overflow-y-auto max-h-[400px] pr-2 custom-scrollbar">
        {sessions.map(chat => (
          <div 
            key={chat.id} 
            onClick={() => handleSelectChat(chat)}
            className={`p-3 border rounded-lg cursor-pointer transition-all group ${
              selectedChat?.id === chat.id ? 'border-indigo-500 bg-indigo-50' : 'border-gray-100 hover:border-indigo-300'
            }`}
          >
            <div className="flex justify-between items-center text-sm">
              <span className="font-semibold text-gray-700 group-hover:text-indigo-700 truncate max-w-[70%]">
                {chat.title || "Phiên chat không tiêu đề"}
              </span>
              <span className="text-[10px] text-gray-400">
                {new Date(chat.created_at || Date.now()).toLocaleDateString('vi-VN')}
              </span>
            </div>
            <p className="text-xs text-gray-500 mt-1 truncate">Bấm để xem chi tiết nội dung...</p>
          </div>
        ))}
      </div>

      {/* Modal chi tiết đoạn chat */}
      {selectedChat && (
        <div className="fixed inset-0 bg-black/60 backdrop-blur-sm flex items-center justify-center p-4 z-50">
          <div className="bg-white rounded-2xl max-w-2xl w-full shadow-2xl flex flex-col max-h-[85vh]">
            {/* Header Modal */}
            <div className="p-4 border-b flex justify-between items-center bg-gray-50 rounded-t-2xl">
              <div>
                <h4 className="font-bold text-gray-800">{selectedChat.title}</h4>
                <p className="text-xs text-gray-500">ID: {selectedChat.id}</p>
              </div>
              <button onClick={() => setSelectedChat(null)} className="p-2 hover:bg-gray-200 rounded-full transition">
                <X size={20} />
              </button>
            </div>

            {/* Nội dung tin nhắn */}
            <div 
              ref={scrollRef}
              className="flex-1 overflow-y-auto p-6 space-y-4 bg-gray-50/50 flex flex-col"
            >
              {/* Observer Trigger Point */}
              <div ref={topObserverRef} className="h-4 flex justify-center">
                {loadingHistory && <Loader2 className="animate-spin text-indigo-500" size={20} />}
              </div>

              {messages.map((msg, idx) => (
                <div 
                  key={msg.id || idx} 
                  className={`flex ${msg.sender_role === 'user' ? 'justify-end' : 'justify-start'}`}
                >
                  <div className={`max-w-[80%] p-3 rounded-2xl text-sm shadow-sm ${
                    msg.sender_role === 'user' 
                      ? 'bg-indigo-600 text-white rounded-tr-none' 
                      : 'bg-white text-gray-800 border border-gray-100 rounded-tl-none'
                  }`}>
                    <div className="text-[10px] uppercase font-bold mb-1 opacity-70">
                      {msg.sender_role === 'user' ? 'Học sinh' : 'EduAI'}
                    </div>
                    {msg.content}
                  </div>
                </div>
              ))}
            </div>

            {/* Footer Modal */}
            <div className="p-4 border-t text-center bg-white rounded-b-2xl">
              <button 
                onClick={() => setSelectedChat(null)}
                className="px-6 py-2 bg-gray-800 text-white rounded-lg hover:bg-gray-900 transition text-sm font-medium"
              >
                Đóng lịch sử
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
};

// Mock data dự phòng (Không xóa theo yêu cầu)
const mockSessions: any[] = [
  {
    id: 1,
    title: 'Giải bài tập Đạo hàm & Tích phân',
    created_at: '2026-03-21T14:30:00Z',
    messages: [
      { sender_role: 'user', content: 'Chào EduAI, giúp mình tính đạo hàm y = x^3 - 3x + 2.' },
      { sender_role: 'assistant', content: 'Chào bạn! Đạo hàm là y\' = 3x^2 - 3.' },
    ]
  }
];

export default ChatHistory;