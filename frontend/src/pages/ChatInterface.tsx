import React, { useState, useRef, useEffect } from 'react';
import {
  Send, Image as ImageIcon, Bot, Plus, Search,
  MessageSquare, PanelLeftClose, PanelLeftOpen
} from 'lucide-react';
import ChatBubble from '../components/Chat/ChatBubble';
import { chatService, type ChatResponse } from '../services/chat';

/* =======================
    Mock Data & Types
======================= */
interface ChatSession {
  id: string;
  title: string;
  timestamp: Date;
}

const ChatInterface: React.FC = () => {
  // --- States cho Sidebar ---
  const [isSidebarOpen, setIsSidebarOpen] = useState(true);
  const [searchQuery, setSearchQuery] = useState('');
  const [sessions, setSessions] = useState<ChatSession[]>([
    { id: '1', title: 'Giải phương trình bậc 2', timestamp: new Date() },
    { id: '2', title: 'Đạo hàm hàm hợp cơ bản', timestamp: new Date() },
  ]);

  // --- States cho Chat chính ---
  const [messages, setMessages] = useState<any[]>([
    {
      id: 1,
      sender: 'bot',
      text: 'Xin chào! Tôi là trợ lý giải toán AI. Bạn có thể nhập câu hỏi hoặc gửi ảnh bài tập nhé!',
    },
  ]);
  const [input, setInput] = useState('');
  const [isTyping, setIsTyping] = useState(false);

  const messagesEndRef = useRef<HTMLDivElement>(null);
  const fileInputRef = useRef<HTMLInputElement>(null);

  useEffect(() => {
    messagesEndRef.current?.scrollIntoView({ behavior: 'smooth' });
  }, [messages, isTyping]);

  // --- Logic xử lý ---
  const createNewChat = () => {
    // 1. Tạo ID và tiêu đề tạm thời cho session mới
    const newSessionId = Date.now().toString();
    const newSession: ChatSession = {
      id: newSessionId,
      title: `Cuộc hội thoại mới ${sessions.length + 1}`,
      timestamp: new Date(),
    };

    // 2. Cập nhật danh sách sessions (Dùng setSessions ở đây)
    setSessions(prev => [newSession, ...prev]);

    // 3. Reset tin nhắn màn hình chính
    setMessages([{
      id: Date.now(),
      sender: 'bot',
      text: 'Cuộc hội thoại mới đã sẵn sàng. Tôi có thể giúp gì cho bạn?',
    }]);

    if (window.innerWidth < 768) setIsSidebarOpen(false);
  };

  const handleSendText = async () => {
    if (!input.trim()) return;
    const userMsg = { id: Date.now(), sender: 'user', text: input };
    setMessages(prev => [...prev, userMsg]);
    setInput('');
    setIsTyping(true);

    try {
      const data = await chatService.solveMathText(input);
      addBotResponse(data);
    } catch (error) {
      addErrorMsg();
    } finally {
      setIsTyping(false);
    }
  };

  const handleImageUpload = async (e: React.ChangeEvent<HTMLInputElement>) => {
  const file = e.target.files?.[0];
  if (!file) return;

  // 1. Tạo URL cục bộ để hiển thị ảnh ngay lập tức trong khung chat
  const localUrl = URL.createObjectURL(file);
  
  // 2. Thêm tin nhắn của người dùng vào danh sách
  const userMsg = {
    id: Date.now(),
    sender: 'user',
    text: 'Đã gửi một ảnh bài tập.',
    imageUrl: localUrl
  };
  setMessages(prev => [...prev, userMsg]);
  setIsTyping(true);

  try {
    // 3. Gọi API upload ảnh lên server
    const data = await chatService.uploadMathImage(file);
    addBotResponse(data);
  } catch (error) {
    addErrorMsg();
  } finally {
    setIsTyping(false);
    // 4. Reset input file để có thể chọn lại chính ảnh đó nếu cần
    if (fileInputRef.current) fileInputRef.current.value = '';
  }
};

  const addBotResponse = (data: ChatResponse) => {
    const botMsg = {
      id: Date.now() + 1,
      sender: 'bot',
      text: `${data.detected_text}\n\n${data.solution}`,
      steps: data.steps,
      imageUrl: data.image_url
    };
    setMessages(prev => [...prev, botMsg]);
  };

  const addErrorMsg = () => {
    setMessages(prev => [...prev, {
      id: Date.now(),
      sender: 'bot',
      text: 'Xin lỗi, đã có lỗi xảy ra khi kết nối với máy chủ AI.'
    }]);
  };

  // Lọc session theo search
  const filteredSessions = sessions.filter(s =>
    s.title.toLowerCase().includes(searchQuery.toLowerCase())
  );

  return (
    <div className="flex h-screen bg-white overflow-hidden">

      {/* SIDEBAR */}
      <aside
        className={`${isSidebarOpen ? 'w-72' : 'w-20'
          } bg-gray-50 border-r flex flex-col transition-all duration-300 ease-in-out relative`}
      >
        {/* Toggle Button */}
        <button
          onClick={() => setIsSidebarOpen(!isSidebarOpen)}
          className="p-3 m-2 hover:bg-gray-200 rounded-lg text-gray-500 transition-colors self-start"
          title={isSidebarOpen ? "Đóng menu" : "Mở menu"}
        >
          {isSidebarOpen ? <PanelLeftClose size={20} /> : <PanelLeftOpen size={20} />}
        </button>

        {/* New Chat Button */}
        <div className="px-3 mb-4">
          <button
            onClick={createNewChat}
            className={`flex items-center gap-3 bg-white border border-gray-200 hover:bg-gray-100 text-gray-700 rounded-2xl p-3 transition-all shadow-sm w-full font-medium ${!isSidebarOpen && 'justify-center p-4'}`}
          >
            <Plus size={20} className="text-indigo-600 shrink-0" />
            {isSidebarOpen && <span>Cuộc hội thoại mới</span>}
          </button>
        </div>

        {/* Search Area */}
        {isSidebarOpen && (
          <div className="px-3 mb-4">
            <div className="relative group">
              <Search className="absolute left-3 top-1/2 -translate-y-1/2 text-gray-400 group-focus-within:text-indigo-500 transition-colors" size={16} />
              <input
                type="text"
                placeholder="Tìm kiếm chat..."
                className="w-full bg-gray-200/50 border-none outline-none py-2 pl-10 pr-4 rounded-xl text-sm focus:ring-1 focus:ring-indigo-200 transition-all"
                value={searchQuery}
                onChange={(e) => setSearchQuery(e.target.value)}
              />
            </div>
          </div>
        )}

        {/* Session List */}
        <div className="flex-1 overflow-y-auto px-2 space-y-1 custom-scrollbar">
          {isSidebarOpen && <p className="px-3 text-[10px] font-bold text-gray-400 uppercase tracking-widest mb-2">Gần đây</p>}

          {filteredSessions.map(session => (
            <button
              key={session.id}
              className={`w-full flex items-center gap-3 p-3 rounded-xl hover:bg-gray-200 transition-colors text-gray-600 group ${!isSidebarOpen && 'justify-center'}`}
            >
              <MessageSquare size={18} className="shrink-0 text-gray-400 group-hover:text-indigo-500" />
              {isSidebarOpen && (
                <span className="text-sm truncate font-medium">{session.title}</span>
              )}
            </button>
          ))}
        </div>
      </aside>

      {/* MAIN CHAT AREA */}
      <main className="flex-1 flex flex-col h-full relative">
        {/* Header */}
        <header className="h-16 border-b flex items-center justify-between px-6 bg-white/80 backdrop-blur-md sticky top-0 z-10">
          <div className="flex items-center gap-3">
            <div className="p-2 bg-indigo-50 rounded-lg">
              <Bot className="text-indigo-600" size={24} />
            </div>
            <div>
              <h2 className="font-bold text-gray-800 leading-none">AI Math Assistant</h2>
              <span className="text-[10px] text-green-500 font-bold uppercase tracking-tighter">Online Mode</span>
            </div>
          </div>
        </header>

        {/* Messages */}
        <div className="flex-1 overflow-y-auto p-4 md:p-8 space-y-8 bg-white custom-scrollbar">
          <div className="max-w-3xl mx-auto space-y-8">
            {messages.map(msg => (
              <ChatBubble key={msg.id} msg={msg} onFeedback={() => { }} />
            ))}

            {isTyping && (
              <div className="flex items-center gap-3 text-sm text-indigo-500 font-medium italic animate-pulse">
                <div className="flex gap-1">
                  <span className="w-1.5 h-1.5 bg-indigo-500 rounded-full animate-bounce"></span>
                  <span className="w-1.5 h-1.5 bg-indigo-500 rounded-full animate-bounce [animation-delay:0.2s]"></span>
                  <span className="w-1.5 h-1.5 bg-indigo-500 rounded-full animate-bounce [animation-delay:0.4s]"></span>
                </div>
                AI đang xử lý công thức...
              </div>
            )}
            <div ref={messagesEndRef} />
          </div>
        </div>

        {/* Input Footer */}
        <footer className="p-4 md:p-6 bg-gradient-to-t from-white via-white to-transparent">
          <div className="max-w-3xl mx-auto">
            <div className="flex gap-2 items-center bg-gray-100 p-2 rounded-2xl shadow-sm focus-within:ring-2 focus-within:ring-indigo-100 transition-all border border-gray-200">
              <button
                onClick={() => fileInputRef.current?.click()}
                className="p-2.5 text-gray-500 hover:text-indigo-600 hover:bg-white rounded-xl transition-all active:scale-95"
              >
                <ImageIcon size={20} />
                <input type="file" ref={fileInputRef} className="hidden" accept="image/*" onChange={handleImageUpload} />
              </button>

              <input
                className="flex-1 bg-transparent outline-none px-2 text-gray-700 text-sm"
                placeholder="Nhập câu hỏi hoặc công thức Toán học..."
                value={input}
                onChange={e => setInput(e.target.value)}
                onKeyDown={e => e.key === 'Enter' && handleSendText()}
              />

              <button
                onClick={handleSendText}
                disabled={!input.trim() || isTyping}
                className="bg-indigo-600 text-white p-2.5 rounded-xl hover:bg-indigo-700 disabled:opacity-30 transition-all active:scale-95 shadow-md"
              >
                <Send size={18} />
              </button>
            </div>
            <p className="text-[10px] text-center text-gray-400 mt-3 font-medium opacity-70">
              {`Hỗ trợ mã LaTeX: $x = \\frac{-b \\pm \\sqrt{b^2-4ac}}{2a}$`}
            </p>
          </div>
        </footer>
      </main>
    </div>
  );
};

export default ChatInterface;