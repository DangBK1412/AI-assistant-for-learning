import React, { useState } from 'react';
import { MessageCircle, X } from 'lucide-react';

/* =======================
   Types
======================= */
interface Message {
  role: 'user' | 'ai';
  content: string;
}

interface ChatSession {
  id: number;
  topic: string;
  date: string;
  messages: Message[];
}

const ChatHistory: React.FC = () => {
  const [selectedChat, setSelectedChat] = useState<ChatSession | null>(null);

  // Mock data với 10 dòng hội thoại (5 User, 5 AI)
  const history: ChatSession[] = [
    {
      id: 1,
      topic: 'Giải bài tập Đạo hàm & Tích phân',
      date: '21/03/2026',
      messages: [
        { role: 'user', content: 'Chào EduAI, giúp mình tính đạo hàm của hàm số y = x^3 - 3x + 2 với.' },
        { role: 'ai', content: 'Chào bạn! Đạo hàm của hàm số này là y\' = 3x^2 - 3. Bạn có muốn mình giải thích chi tiết các bước không?' },
        { role: 'user', content: 'Có nha, hãy giải thích quy tắc dùng ở đây.' },
        { role: 'ai', content: 'Ở đây chúng ta dùng quy tắc đạo hàm của hàm đa thức: d/dx(x^n) = n*x^(n-1). Với x^3 đạo hàm ra 3x^2, còn -3x đạo hàm ra -3.' },
        { role: 'user', content: 'Hiểu rồi. Vậy tại sao số 2 lại biến mất vậy?' },
        { role: 'ai', content: 'Vì 2 là hằng số. Đạo hàm của một hằng số bất kỳ luôn bằng 0 đó bạn.' },
        { role: 'user', content: 'À mình nhớ rồi. Vậy tiếp tục tính tích phân của kết quả đó từ 0 đến 1 được không?' },
        { role: 'ai', content: 'Được chứ! Tích phân của (3x^2 - 3) từ 0 đến 1 sẽ là [x^3 - 3x] thế cận từ 0 đến 1. Kết quả là (1-3) - (0-0) = -2.' },
        { role: 'user', content: 'Kết quả âm có ý nghĩa gì trong trường hợp này?' },
        { role: 'ai', content: 'Trong hình học, giá trị âm của tích phân xác định cho biết phần diện tích đó nằm phía dưới trục hoành (trục Ox).' },
      ]
    },
    {
      id: 2,
      topic: 'Lý thuyết Hình học không gian',
      date: '20/03/2026',
      messages: [
        { role: 'user', content: 'Cho mình hỏi công thức tính thể tích khối chóp.' },
        { role: 'ai', content: 'Công thức là V = 1/3 * B * h, trong đó B là diện tích đáy và h là chiều cao.' },
        // ... bạn có thể thêm các dòng tương tự cho session này
      ]
    }
  ];

  return (
    <div className="bg-white p-6 rounded-xl border border-gray-100 h-full">
      <h3 className="font-bold mb-4 flex items-center gap-2">
        <MessageCircle size={18} className="text-indigo-600"/> Lịch sử hội thoại
      </h3>
      
      <div className="space-y-3 overflow-y-auto max-h-[400px] pr-2 custom-scrollbar">
        {history.map(chat => (
          <div 
            key={chat.id} 
            onClick={() => setSelectedChat(chat)}
            className="p-3 border border-gray-100 rounded-lg cursor-pointer hover:border-indigo-500 hover:bg-indigo-50/30 transition-all group"
          >
            <div className="flex justify-between items-center text-sm">
              <span className="font-semibold text-gray-700 group-hover:text-indigo-700">{chat.topic}</span>
              <span className="text-xs text-gray-400">{chat.date}</span>
            </div>
            <p className="text-xs text-gray-500 mt-1 truncate">
              {chat.messages[0].content}
            </p>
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
                <h4 className="font-bold text-gray-800">{selectedChat.topic}</h4>
                <p className="text-xs text-gray-500">{selectedChat.date}</p>
              </div>
              <button 
                onClick={() => setSelectedChat(null)}
                className="p-2 hover:bg-gray-200 rounded-full transition"
              >
                <X size={20} />
              </button>
            </div>

            {/* Nội dung tin nhắn */}
            <div className="flex-1 overflow-y-auto p-6 space-y-4 bg-gray-50/50">
              {selectedChat.messages.map((msg, idx) => (
                <div 
                  key={idx} 
                  className={`flex ${msg.role === 'user' ? 'justify-end' : 'justify-start'}`}
                >
                  <div className={`max-w-[80%] p-3 rounded-2xl text-sm shadow-sm ${
                    msg.role === 'user' 
                      ? 'bg-indigo-600 text-white rounded-tr-none' 
                      : 'bg-white text-gray-800 border border-gray-100 rounded-tl-none'
                  }`}>
                    <div className="text-[10px] uppercase font-bold mb-1 opacity-70">
                      {msg.role === 'user' ? 'Học sinh' : 'EduAI'}
                    </div>
                    {msg.content}
                  </div>
                </div>
              ))}
            </div>

            {/* Footer Modal */}
            <div className="p-4 border-t text-center">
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

export default ChatHistory;