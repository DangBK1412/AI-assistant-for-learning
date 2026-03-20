import React, { useState, useRef, useEffect } from 'react';
import { Send, Image as ImageIcon, Bot } from 'lucide-react';
import ChatBubble from '../components/ChatBubble';
import { chatService, type ChatResponse } from '../services/chat';

const ChatInterface: React.FC = () => {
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

  // Cuộn xuống khi có tin nhắn mới
  useEffect(() => {
    messagesEndRef.current?.scrollIntoView({ behavior: 'smooth' });
  }, [messages, isTyping]);

  // Xử lý gửi tin nhắn chữ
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

  // Xử lý gửi ảnh
  const handleImageUpload = async (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (!file) return;

    // Hiển thị ảnh xem trước ngay lập tức cho người dùng
    const localUrl = URL.createObjectURL(file);
    setMessages(prev => [...prev, {
      id: Date.now(),
      sender: 'user',
      text: 'Đã gửi một ảnh bài tập.',
      imageUrl: localUrl
    }]);

    setIsTyping(true);

    try {
      const data = await chatService.uploadMathImage(file);
      addBotResponse(data);
    } catch (error) {
      addErrorMsg();
    } finally {
      setIsTyping(false);
      if (fileInputRef.current) fileInputRef.current.value = '';
    }
  };

  // Helper: Thêm phản hồi của Bot vào danh sách
  const addBotResponse = (data: ChatResponse) => {
    const botMsg = {
      id: Date.now() + 1,
      sender: 'bot',
      isStreaming: true,
      text: `${data.detected_text}\n\n${data.solution}`,
      steps: data.steps,
      imageUrl: data.image_url // Nếu backend trả về URL ảnh đã xử lý
    };
    setMessages(prev => [...prev, botMsg]);
  };

  // Helper: Thêm thông báo lỗi
  const addErrorMsg = () => {
    setMessages(prev => [...prev, {
      id: Date.now(),
      sender: 'bot',
      text: 'Xin lỗi, đã có lỗi xảy ra khi kết nối với máy chủ AI.'
    }]);
  };

  return (
    <div className="flex flex-col h-screen bg-gray-50">
      {/* Header */}
      <div className="p-4 border-b bg-white flex items-center justify-between shadow-sm">
        <div className="flex items-center gap-2">
          <Bot className="text-indigo-600" />
          <h2 className="font-bold text-gray-800">AI Math Helper</h2>
        </div>
        <div className="text-xs text-green-500 font-medium bg-green-50 px-2 py-1 rounded-full">
          Hệ thống trực tuyến
        </div>
      </div>

      {/* Messages Area */}
      <div className="flex-1 overflow-y-auto p-4 space-y-6">
        {messages.map(msg => (
          <ChatBubble key={msg.id} msg={msg} />
        ))}
        {isTyping && (
           <div className="flex items-center gap-2 text-xs text-gray-400 italic">
              <div className="flex gap-1">
                <span className="w-1 h-1 bg-gray-400 rounded-full animate-bounce"></span>
                <span className="w-1 h-1 bg-gray-400 rounded-full animate-bounce [animation-delay:0.2s]"></span>
                <span className="w-1 h-1 bg-gray-400 rounded-full animate-bounce [animation-delay:0.4s]"></span>
              </div>
              AI đang phân tích dữ liệu...
           </div>
        )}
        <div ref={messagesEndRef} />
      </div>

      {/* Input Area */}
      <div className="p-4 bg-white border-t">
        <div className="max-w-4xl mx-auto flex gap-2 items-center bg-gray-100 p-2 rounded-2xl shadow-inner focus-within:ring-2 focus-within:ring-indigo-200 transition-all">
          {/* Nút Upload Ảnh */}
          <button 
            onClick={() => fileInputRef.current?.click()}
            className="p-2 text-gray-500 hover:text-indigo-600 hover:bg-white rounded-xl transition-all"
            title="Tải ảnh lên"
          >
            <ImageIcon size={20} />
            <input 
              type="file" 
              ref={fileInputRef} 
              className="hidden" 
              accept="image/*" 
              onChange={handleImageUpload} 
            />
          </button>

          {/* Ô nhập Text */}
          <input
            className="flex-1 bg-transparent outline-none px-2 text-sm text-gray-700"
            placeholder="Nhập câu hỏi toán học hoặc gửi ảnh..."
            value={input}
            onChange={e => setInput(e.target.value)}
            onKeyDown={e => e.key === 'Enter' && handleSendText()}
          />

          {/* Nút Gửi */}
          <button 
            onClick={handleSendText}
            className="bg-indigo-600 text-white p-2 rounded-xl hover:bg-indigo-700 disabled:opacity-50 disabled:cursor-not-allowed shadow-md transition-all"
            disabled={!input.trim() || isTyping}
          >
            <Send size={18} />
          </button>
        </div>
        <p className="text-[10px] text-center text-gray-400 mt-2 italic">
           Mẹo: Sử dụng ký hiệu $ trước và sau công thức (VD: $x^2$) để hiển thị đẹp hơn.
        </p>
      </div>
    </div>
  );
};

export default ChatInterface;