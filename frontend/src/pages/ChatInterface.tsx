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

interface Message {
  id: number;
  sender: 'user' | 'bot';
  text?: string;
  imageUrl?: string;
  isOptimistic?: boolean;
  steps?: any[];
}

const ChatInterface: React.FC = () => {
  const [isSidebarOpen, setIsSidebarOpen] = useState(true);
  const [searchQuery, setSearchQuery] = useState('');
  const [zoomUrl, setZoomUrl] = useState<string | null>(null);
  const [sessions, setSessions] = useState<ChatSession[]>([
    { id: '1', title: 'Giải phương trình bậc 2', timestamp: new Date() },
    { id: '2', title: 'Đạo hàm hàm hợp cơ bản', timestamp: new Date() },
  ]);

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

  // scroll auto if there new chat
  useEffect(() => {
    messagesEndRef.current?.scrollIntoView({ behavior: 'smooth' });
  }, [messages, isTyping]);

  // ESC to close zoom
  useEffect(() => {
    const handleEsc = (e: KeyboardEvent) => {
      if (e.key === 'Escape') setZoomUrl(null);
    };
    window.addEventListener('keydown', handleEsc);
    return () => window.removeEventListener('keydown', handleEsc);
  }, []);

  const createNewChat = () => {
    const newSessionId = Date.now().toString();
    const newSession: ChatSession = {
      id: newSessionId,
      title: `Cuộc hội thoại mới ${sessions.length + 1}`,
      timestamp: new Date(),
    };
    setSessions(prev => [newSession, ...prev]);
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

    const localUrl = URL.createObjectURL(file);
    const tempId = Date.now();
    const userMsg: Message = {
      id: tempId,
      sender: 'user',
      imageUrl: localUrl,
      isOptimistic: true
    };

    setMessages(prev => [...prev, userMsg]);
    setIsTyping(true);

    try {
      const data = await chatService.uploadMathImage(file);
      setMessages(prev => prev.map(m => m.id === tempId ? { ...m, isOptimistic: false } : m));
      addBotResponse(data);
    } catch (error) {
      setMessages(prev => prev.map(m => m.id === tempId ? { ...m, isOptimistic: false } : m));
      addErrorMsg();
    } finally {
      setIsTyping(false);
      if (fileInputRef.current) fileInputRef.current.value = '';
    }
  };

  const addBotResponse = (data: ChatResponse) => {
    setMessages(prev => [...prev, {
      id: Date.now() + 1,
      sender: 'bot',
      text: data.solution,
      steps: data.steps,
    }]);
  };

  const addErrorMsg = () => {
    setMessages(prev => [...prev, {
      id: Date.now(),
      sender: 'bot',
      text: 'Xin lỗi, đã có lỗi xảy ra khi kết nối với máy chủ AI.'
    }]);
  };

  const filteredSessions = sessions.filter(s =>
    s.title.toLowerCase().includes(searchQuery.toLowerCase())
  );

  return (
    /* MAIN CONTAINER */
    <div className="flex h-full w-full bg-white overflow-hidden font-sans">

      {/* SIDEBAR CHAT: chat scroll */}
      <aside
        className={`${isSidebarOpen ? 'w-72' : 'w-20'} 
          bg-gray-50 border-r border-gray-200 flex flex-col transition-all duration-300 ease-in-out shrink-0 h-full`}
      >
        {/* Header Sidebar: FIXED */}
        <div className="p-4 shrink-0">
          <button
            onClick={() => setIsSidebarOpen(!isSidebarOpen)}
            className="p-2 hover:bg-gray-200 rounded-lg text-gray-500 transition-colors mb-2"
          >
            {isSidebarOpen ? <PanelLeftClose size={20} /> : <PanelLeftOpen size={20} />}
          </button>

          <button
            onClick={createNewChat}
            className={`flex items-center gap-3 bg-white border border-gray-200 hover:bg-gray-100 text-gray-700 rounded-xl p-3 transition-all shadow-sm w-full font-medium ${!isSidebarOpen && 'justify-center p-3'}`}
          >
            <Plus size={20} className="text-indigo-600 shrink-0" />
            {isSidebarOpen && <span className="truncate">Hội thoại mới</span>}
          </button>
        </div>

        {/* Search: FIXED */}
        {isSidebarOpen && (
          <div className="px-4 mb-4 shrink-0">
            <div className="relative group">
              <Search className="absolute left-3 top-1/2 -translate-y-1/2 text-gray-400 group-focus-within:text-indigo-500 transition-colors" size={16} />
              <input
                type="text"
                placeholder="Tìm kiếm..."
                className="w-full bg-gray-200/50 border-none outline-none py-2 pl-10 pr-4 rounded-xl text-sm focus:ring-2 focus:ring-indigo-100 transition-all"
                value={searchQuery}
                onChange={(e) => setSearchQuery(e.target.value)}
              />
            </div>
          </div>
        )}

        {/* List Sessions: SIDE BAR SCROLL */}
        <div className="flex-1 overflow-y-auto px-2 space-y-1 custom-scrollbar pb-4">
          {isSidebarOpen && <p className="px-3 text-[10px] font-bold text-gray-400 uppercase tracking-widest mb-2">Gần đây</p>}
          {filteredSessions.map(session => (
            <button
              key={session.id}
              className={`w-full flex items-center gap-3 p-3 rounded-xl hover:bg-gray-200 transition-colors text-gray-600 group ${!isSidebarOpen && 'justify-center'}`}
            >
              <MessageSquare size={18} className="shrink-0 text-gray-400 group-hover:text-indigo-500" />
              {isSidebarOpen && <span className="text-sm truncate font-medium">{session.title}</span>}
            </button>
          ))}
        </div>
      </aside>

      {/* 3. MAIN CHAT */}
      <main className="flex-1 flex flex-col h-full min-w-0 relative bg-white">
        
        {/* Header Chat: FIXED */}
        <header className="h-16 border-b border-gray-100 flex items-center justify-between px-6 bg-white shrink-0 z-10 shadow-sm">
          <div className="flex items-center gap-3">
            <div className="p-2 bg-indigo-50 rounded-lg">
              <Bot className="text-indigo-600" size={24} />
            </div>
            <div>
              <h2 className="font-bold text-gray-800 leading-none">AI Math Assistant</h2>
              <span className="text-[10px] text-green-500 font-bold uppercase tracking-wider">Trực tuyến</span>
            </div>
          </div>
        </header>

        {/* Messages: CHAT SCROLL */}
        <div className="flex-1 overflow-y-auto p-4 md:p-8 space-y-8 custom-scrollbar">
          <div className="max-w-3xl mx-auto">
            {messages.map((msg) => (
              <div key={msg.id} className="mb-8 last:mb-0">
                <ChatBubble
                  msg={msg}
                  onFeedback={() => { }}
                  onImageClick={(url) => setZoomUrl(url)}
                />
              </div>
            ))}

            {isTyping && (
              <div className="flex items-center gap-3 text-sm text-indigo-500 font-medium italic animate-pulse mt-4">
                <div className="flex gap-1">
                  <span className="w-1.5 h-1.5 bg-indigo-500 rounded-full animate-bounce"></span>
                  <span className="w-1.5 h-1.5 bg-indigo-500 rounded-full animate-bounce [animation-delay:0.2s]"></span>
                  <span className="w-1.5 h-1.5 bg-indigo-500 rounded-full animate-bounce [animation-delay:0.4s]"></span>
                </div>
                AI đang giải toán...
              </div>
            )}
            <div ref={messagesEndRef} />
          </div>
        </div>

        {/* Input Footer: Cố định ở đáy */}
        <footer className="p-4 md:p-6 bg-white border-t border-gray-100 shrink-0">
          <div className="max-w-3xl mx-auto">
            <div className="flex gap-2 items-center bg-gray-50 p-2 rounded-2xl shadow-inner focus-within:ring-2 focus-within:ring-indigo-100 transition-all border border-gray-200">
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
                className="bg-indigo-600 text-white p-2.5 rounded-xl hover:bg-indigo-700 disabled:opacity-30 transition-all active:scale-95 shadow-md shrink-0"
              >
                <Send size={18} />
              </button>
            </div>
            <p className="text-[10px] text-center text-gray-400 mt-3 font-medium opacity-70">
              {`Hỗ trợ mã LaTeX: $x = \frac{-b \pm \sqrt{b^2-4ac}}{2a}$`}
            </p>
          </div>
        </footer>
      </main>

      {/* --- MODAL image zoom */}
      {zoomUrl && (
        <div
          className="fixed inset-0 z-[1000] bg-black/90 backdrop-blur-sm flex items-center justify-center p-4 md:p-10"
          onClick={() => setZoomUrl(null)}
        >
          <div className="relative max-w-5xl w-full h-full flex items-center justify-center">
            <img
              src={zoomUrl}
              className="max-w-full max-h-full object-contain rounded-lg shadow-2xl animate-in zoom-in-95 duration-300"
              alt="Zoomed math problem"
            />
            <button className="absolute top-4 right-4 p-2 bg-white/10 hover:bg-white/20 rounded-full text-white transition-colors">
              <Plus size={24} className="rotate-45" /> {/* close button X */}
            </button>
          </div>
        </div>
      )}
    </div>
  );
};

export default ChatInterface;