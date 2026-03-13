import React, { useState, useRef, useEffect } from 'react';
import { Send, Image as ImageIcon, Bot, User } from 'lucide-react';
import SolutionStep from '../components/SolutionStep';
// import api from '../services/api';

/* =======================
   Types
======================= */

type Sender = 'user' | 'bot';

type StepItem = {
  title: string;
  content: string;
  formula?: string;
};

type Message = {
  id: number;
  sender: Sender;
  text: string;
  steps?: StepItem[] | null;
  isImage?: boolean;
};

/* =======================
   Component
======================= */

const ChatInterface: React.FC = () => {
  const [messages, setMessages] = useState<Message[]>([
    {
      id: 1,
      sender: 'bot',
      text: 'Xin chào! Mình có thể giúp gì cho bài tập hôm nay?',
    },
  ]);

  const [input, setInput] = useState<string>('');
  const [isTyping, setIsTyping] = useState<boolean>(false);

  const messagesEndRef = useRef<HTMLDivElement | null>(null);
  const fileInputRef = useRef<HTMLInputElement | null>(null);

  const scrollToBottom = (): void => {
    messagesEndRef.current?.scrollIntoView({ behavior: 'smooth' });
  };

  useEffect(() => {
    scrollToBottom();
  }, [messages]);

  const handleSend = async (): Promise<void> => {
    if (!input.trim()) return;

    const userMsg: Message = {
      id: Date.now(),
      sender: 'user',
      text: input,
    };

    setMessages((prev) => [...prev, userMsg]);
    setInput('');
    setIsTyping(true);

    try {
      // --- LOGIC CALL API GO ---
      // const response = await api.post('/chat', { message: input });
      // const botData = response.data;

      // --- MOCK DATA ---
      setTimeout(() => {
        const isMathQuestion =
          input.includes('giải') || input.includes('toán');

        const botMsg: Message = {
          id: Date.now() + 1,
          sender: 'bot',
          text: isMathQuestion
            ? 'Đây là hướng dẫn giải bài toán của bạn:'
            : `Bạn vừa nói: "${input}". Hiện tại mình đang học, bạn hãy thử hỏi một bài toán nhé!`,
          steps: isMathQuestion
            ? [
                {
                  title: 'Phân tích đề bài',
                  content:
                    'Xác định các biến số đã cho và yêu cầu cần tìm.',
                  formula: 'x + 5 = 10',
                },
                {
                  title: 'Chuyển vế đổi dấu',
                  content: 'Chuyển hằng số sang vế phải.',
                  formula: 'x = 10 - 5',
                },
                {
                  title: 'Kết quả',
                  content: 'Thực hiện phép trừ để tìm x.',
                  formula: 'x = 5',
                },
              ]
            : null,
        };

        setMessages((prev) => [...prev, botMsg]);
        setIsTyping(false);
      }, 1500);
    } catch (error) {
      console.error('Chat error', error);
      setIsTyping(false);
    }
  };

  const handleImageUpload = (
    e: React.ChangeEvent<HTMLInputElement>
  ): void => {
    const file = e.target.files?.[0];
    if (!file) return;

    const userMsg: Message = {
      id: Date.now(),
      sender: 'user',
      text: `Đã tải lên ảnh: ${file.name}`,
      isImage: true,
    };

    setMessages((prev) => [...prev, userMsg]);
    // Gửi FormData lên backend Go tại đây
  };

  return (
    <div className="flex flex-col h-full bg-white">
      {/* Header */}
      <div className="p-4 border-b border-gray-200 bg-white shadow-sm flex items-center justify-between">
        <h2 className="text-lg font-semibold text-gray-800 flex items-center gap-2">
          <Bot className="text-indigo-600" /> Trợ lý học tập AI
        </h2>
        <span className="text-xs bg-green-100 text-green-700 px-2 py-1 rounded-full">
          Online
        </span>
      </div>

      {/* Chat Area */}
      <div className="flex-1 overflow-y-auto p-4 space-y-6 bg-gray-50">
        {messages.map((msg) => (
          <div
            key={msg.id}
            className={`flex ${
              msg.sender === 'user'
                ? 'justify-end'
                : 'justify-start'
            }`}
          >
            <div
              className={`flex gap-3 max-w-[80%] ${
                msg.sender === 'user'
                  ? 'flex-row-reverse'
                  : 'flex-row'
              }`}
            >
              {/* Avatar */}
              <div
                className={`w-8 h-8 rounded-full flex items-center justify-center flex-shrink-0 ${
                  msg.sender === 'user'
                    ? 'bg-indigo-600 text-white'
                    : 'bg-green-600 text-white'
                }`}
              >
                {msg.sender === 'user' ? (
                  <User size={16} />
                ) : (
                  <Bot size={16} />
                )}
              </div>

              {/* Bubble */}
              <div
                className={`p-3 rounded-2xl shadow-sm ${
                  msg.sender === 'user'
                    ? 'bg-indigo-600 text-white rounded-tr-none'
                    : 'bg-white text-gray-800 border border-gray-200 rounded-tl-none'
                }`}
              >
                <p className="whitespace-pre-wrap">{msg.text}</p>

                {msg.sender === 'bot' && msg.steps && (
                  <SolutionStep steps={msg.steps} />
                )}
              </div>
            </div>
          </div>
        ))}

        {isTyping && (
          <div className="flex justify-start">
            <div className="bg-white border border-gray-200 px-4 py-2 rounded-full text-gray-500 text-sm italic">
              AI đang suy nghĩ...
            </div>
          </div>
        )}

        <div ref={messagesEndRef} />
      </div>

      {/* Input Area */}
      <div className="p-4 bg-white border-t border-gray-200">
        <div className="flex items-center gap-2 bg-gray-100 p-2 rounded-xl">
          <button
            onClick={() => fileInputRef.current?.click()}
            className="p-2 text-gray-500 hover:text-indigo-600 hover:bg-white rounded-lg transition"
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

          <input
            type="text"
            className="flex-1 bg-transparent border-none outline-none px-4 py-2 text-gray-800 placeholder-gray-500"
            placeholder="Đặt câu hỏi hoặc tải ảnh bài tập..."
            value={input}
            onChange={(e) => setInput(e.target.value)}
            onKeyDown={(e) => e.key === 'Enter' && handleSend()}
          />

          <button
            onClick={handleSend}
            className={`p-2 rounded-xl transition ${
              input.trim()
                ? 'bg-indigo-600 text-white hover:bg-indigo-700'
                : 'bg-gray-200 text-gray-400 cursor-not-allowed'
            }`}
            disabled={!input.trim()}
          >
            <Send size={20} />
          </button>
        </div>
      </div>
    </div>
  );
};

export default ChatInterface;