import React, { useState, useRef, useEffect, useCallback } from 'react';
import {
  Send, Image as ImageIcon, Bot, Plus, Search,
  MessageSquare, PanelLeftClose, PanelLeftOpen,
  Brain,
} from 'lucide-react';

import { type ChatSession, type Message } from '../components/Chat/ChatType';
import ChatBubble from '../components/Chat/ChatBubble';
import { chatService, type ChatResponse } from '../services/chat';
import { useAuth } from '../context/AuthContext';
import { academicService } from '../services/academic';

const ChatInterface: React.FC = () => {
  const [isSidebarOpen, setIsSidebarOpen] = useState(true);
  const [searchQuery, setSearchQuery] = useState('');
  const [zoomUrl, setZoomUrl] = useState<string | null>(null);
  const { user } = useAuth();

  // Sử dụng đúng Interface ChatSession
  const [sessions, setSessions] = useState<ChatSession[]>([]);
  // Sử dụng đúng Interface Message
  const [messages, setMessages] = useState<Message[]>([]);
  const [currentSessionId, setCurrentSessionId] = useState<string | null>(null);

  const [currentQuizStep, setCurrentQuizStep] = useState(0);
  const [input, setInput] = useState('');
  const [isTyping, setIsTyping] = useState(false);

  const messagesEndRef = useRef<HTMLDivElement>(null);
  const fileInputRef = useRef<HTMLInputElement>(null);

  const streamingTextRef = useRef<string>("");

  const initData = useCallback(async () => {
    try {
      const res = await chatService.getMySessions(1, 20);
      // Map dữ liệu từ API sang ChatSession interface
      const formattedSessions: ChatSession[] = res.data.map((s: any) => ({
        id: s.id.toString(),
        title: s.title || 'Hội thoại mới',
        timestamp: new Date(s.created_at),
        mode: 'chat'
      }));
      setSessions(formattedSessions);
    } catch (error) {
      setSessions([
        { id: '1', title: 'Giải phương trình bậc 2', timestamp: new Date(), mode: 'chat' },
        { id: '2', title: 'Đạo hàm hàm hợp cơ bản', timestamp: new Date(), mode: 'chat' },
      ]);
    }
  }, []);

  useEffect(() => { initData(); }, [initData]);

  useEffect(() => {
    messagesEndRef.current?.scrollIntoView({ behavior: 'smooth' });
  }, [messages, isTyping]);

  const selectSession = async (sessionId: string) => {
    if (sessionId === 'quiz_mode') return;

    setCurrentSessionId(sessionId);
    setIsTyping(true);
    try {
      const history = await chatService.getChatHistory(Number(sessionId));
      const formattedMsgs: Message[] = history.data.reverse().map((m: any) => ({
        id: m.id,
        sender: m.sender_role === 'assistant' ? 'bot' : 'user',
        text: m.content,
        timestamp: new Date(m.created_at),
        steps: m.reasoning_steps ? (m.reasoning_steps as any) : null
      }));
      setMessages(formattedMsgs);
    } catch (error) {
      addErrorMsg();
    } finally {
      setIsTyping(false);
    }
  };

  const createNewChat = async () => {
    try {
      let classIdToPass: number | undefined = undefined;

      if (user && user.role === 'student') {
        const academicInfo = await academicService.getStudentAcademicInfo(user.id);
        classIdToPass = academicInfo.class_id;
      }

      const newSess = await chatService.createSession(classIdToPass);
      const formattedSess: ChatSession = {
        id: newSess.id.toString(),
        title: newSess.title || 'Hội thoại mới',
        timestamp: new Date(),
        mode: 'chat'
      };
      setSessions(prev => [formattedSess, ...prev]);
      setCurrentSessionId(formattedSess.id);
      setMessages([{
        id: Date.now(),
        sender: 'bot',
        text: 'Cuộc hội thoại mới đã sẵn sàng. Tôi có thể giúp gì cho bạn?',
        timestamp: new Date()
      }]);
    } catch (error) {
      addErrorMsg();
    }
    if (window.innerWidth < 768) setIsSidebarOpen(false);
  };

  const createNewQuiz = () => {
    setCurrentSessionId('quiz_mode');
    setCurrentQuizStep(0);
    // Khởi tạo Quiz từ Mock Data
    setMessages([mockQuizMessages[0], mockQuizMessages[2]]);
    if (window.innerWidth < 768) setIsSidebarOpen(false);
  };

  const handleSendText = async () => {
    if (!input.trim() || isTyping || !currentSessionId) return;

    const textToSend = input;
    const userMsgId = Date.now();
    const botMsgId = userMsgId + 1;
    streamingTextRef.current = "";

    setMessages(prev => [...prev,
    { id: userMsgId, sender: 'user', text: textToSend, timestamp: new Date() },
    { id: botMsgId, sender: 'bot', text: '', timestamp: new Date(), isStreaming: true }
    ]);
    setInput('');
    setIsTyping(true);

    try {
      await chatService.sendMessageStream(
        Number(currentSessionId),
        textToSend,
        (rawChunk) => {
          // rawChunk thường có dạng: 'data: {"content": "ABC"}'
          let cleanContent = "";

          try {
            // Loại bỏ tiền tố "data: " nếu có
            const jsonStr = rawChunk.startsWith("data: ")
              ? rawChunk.replace("data: ", "").trim()
              : rawChunk.trim();

            if (jsonStr === "[DONE]") return; // Bỏ qua tín hiệu kết thúc

            const parsed = JSON.parse(jsonStr);
            cleanContent = parsed.content || "";
          } catch (e) {
            // Nếu không phải JSON (văn bản thuần), giữ nguyên
            cleanContent = rawChunk;
          }

          streamingTextRef.current += cleanContent;
          // ----------------------------

          setMessages(prev => {
            const botIdx = prev.findIndex(m => m.id === botMsgId);
            if (botIdx === -1) return prev;
            const newMsgs = [...prev];
            newMsgs[botIdx] = { ...newMsgs[botIdx], text: streamingTextRef.current };
            return newMsgs;
          });
        },
        () => {
          setIsTyping(false);
          setMessages(prev => prev.map(m => m.id === botMsgId ? { ...m, isStreaming: false } : m));
        },
        (err) => {
          setIsTyping(false);
          console.error(err);
        }
      );
    } catch (error) {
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
      isOptimistic: true,
      timestamp: new Date()
    };

    setMessages(prev => [...prev, userMsg]);
    setIsTyping(true);

    try {
      const data = await chatService.uploadMathImage(file);
      setMessages(prev => prev.map(m => m.id === tempId ? { ...m, isOptimistic: false } : m));
      addBotResponse(data);
    } catch (error) {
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
      timestamp: new Date()
    }]);
  };

  const addErrorMsg = () => {
    setMessages(prev => [...prev, {
      id: Date.now(),
      sender: 'bot',
      text: 'Xin lỗi, đã có lỗi xảy ra.',
      timestamp: new Date()
    }]);
  };

  const handleQuizAnswer = (isCorrect: boolean) => {
    const feedbackMsg = isCorrect ? "Chính xác! 🎉" : "Chưa đúng rồi. 💪";
    setMessages(prev => [...prev, {
      id: Date.now(),
      sender: 'bot',
      text: feedbackMsg,
      timestamp: new Date()
    }]);

    const nextIdx = mockQuizMessages.findIndex((m, i) => i > currentQuizStep && m.quizData);
    setIsTyping(true);

    setTimeout(() => {
      if (nextIdx !== -1) {
        setCurrentQuizStep(nextIdx);
        setMessages(prev => [...prev, mockQuizMessages[nextIdx]]);
      } else {
        setMessages(prev => [...prev, {
          id: Date.now(),
          sender: 'bot',
          text: 'Hoàn thành Quiz! 🏆',
          timestamp: new Date()
        }]);
      }
      setIsTyping(false);
    }, 1000);
  };

  const filteredSessions = sessions.filter(s => (s.title || '').toLowerCase().includes(searchQuery.toLowerCase()));

  const mockQuizMessages: Message[] = [
    { id: 1, sender: 'bot', text: 'Chào mừng bạn đến với Quiz!', timestamp: new Date() },
    { id: 2, sender: 'user', text: 'Sẵn sàng.', timestamp: new Date() },
    {
      id: 3,
      sender: 'bot',
      timestamp: new Date(),
      quizData: {
        question: "Nghiệm của $x^2-5x+6=0$?",
        options: ["1;6", "2;3", "-2;-3", "VN"],
        correctAnswer: 1,
        explanation: "Phân tích nhân tử $(x-2)(x-3)=0$."
      }
    },
  ];

  return (
    <div className="flex h-full w-full bg-white overflow-hidden font-sans">
      <aside className={`${isSidebarOpen ? 'w-72' : 'w-20'} bg-gray-50 border-r border-gray-200 flex flex-col transition-all duration-300 h-full`}>
        <div className="p-4 shrink-0">
          <button onClick={() => setIsSidebarOpen(!isSidebarOpen)} className="p-2 hover:bg-gray-200 rounded-lg text-gray-500 mb-2">
            {isSidebarOpen ? <PanelLeftClose size={20} /> : <PanelLeftOpen size={20} />}
          </button>
          <button onClick={createNewChat} className={`flex items-center gap-3 bg-white border border-gray-200 hover:bg-gray-100 p-3 rounded-xl mb-2 w-full font-medium ${!isSidebarOpen && 'justify-center'}`}>
            <Plus size={20} className="text-indigo-600" />
            {isSidebarOpen && <span className="truncate">Hội thoại mới</span>}
          </button>
          <button onClick={createNewQuiz} className={`flex items-center gap-3 bg-indigo-50 border border-indigo-100 hover:bg-indigo-100 p-3 rounded-xl w-full font-medium ${!isSidebarOpen && 'justify-center'}`}>
            <Brain size={20} className="text-indigo-600" />
            {isSidebarOpen && <span className="truncate">Luyện tập Quiz</span>}
          </button>
        </div>

        {isSidebarOpen && (
          <div className="px-4 mb-4 shrink-0">
            <div className="relative group">
              <Search className="absolute left-3 top-1/2 -translate-y-1/2 text-gray-400" size={16} />
              <input type="text" className="w-full bg-gray-200/50 py-2 pl-10 pr-4 rounded-xl text-sm outline-none" placeholder="Tìm kiếm..." value={searchQuery} onChange={e => setSearchQuery(e.target.value)} />
            </div>
          </div>
        )}

        <div className="flex-1 overflow-y-auto px-2 space-y-1 custom-scrollbar pb-4">
          {isSidebarOpen && <p className="px-3 text-[10px] font-bold text-gray-400 uppercase mb-2">Gần đây</p>}
          {filteredSessions.map(session => (
            <button
              key={session.id}
              onClick={() => selectSession(session.id.toString())}
              className={`w-full flex items-center gap-3 p-3 rounded-xl hover:bg-gray-200 transition-colors text-gray-600 ${currentSessionId === session.id.toString() ? 'bg-gray-200' : ''} ${!isSidebarOpen && 'justify-center'}`}
            >
              <MessageSquare size={18} className="shrink-0 text-gray-400" />
              {isSidebarOpen && <span className="text-sm truncate font-medium">{session.title}</span>}
            </button>
          ))}
        </div>
      </aside>

      <main className="flex-1 flex flex-col h-full min-w-0 relative bg-white">
        <header className="h-16 border-b border-gray-100 flex items-center justify-between px-6 bg-white shrink-0 z-10 shadow-sm">
          <div className="flex items-center gap-3">
            <div className="p-2 bg-indigo-50 rounded-lg"><Bot className="text-indigo-600" size={24} /></div>
            <div>
              <h2 className="font-bold text-gray-800">AI Math Assistant</h2>
              <span className="text-[10px] text-green-500 font-bold uppercase tracking-wider">Trực tuyến</span>
            </div>
          </div>
        </header>

        <div className="flex-1 overflow-y-auto p-4 md:p-8 space-y-8 custom-scrollbar">
          <div className="max-w-3xl mx-auto">
            {messages.map((msg) => (
              <ChatBubble
                key={msg.id} msg={msg}
                onFeedback={() => { }}
                isLoading={msg.sender === 'bot' && msg.isStreaming && !msg.text}
                onImageClick={setZoomUrl}
                onQuizAnswer={handleQuizAnswer} />
            ))}
            {/* {isTyping && (
              <div className="flex items-center gap-3 text-sm text-indigo-500 font-medium italic animate-pulse mt-4">
                <div className="flex gap-1">
                  <span className="w-1.5 h-1.5 bg-indigo-500 rounded-full animate-bounce"></span>
                  <span className="w-1.5 h-1.5 bg-indigo-500 rounded-full animate-bounce [animation-delay:0.2s]"></span>
                  <span className="w-1.5 h-1.5 bg-indigo-500 rounded-full animate-bounce [animation-delay:0.4s]"></span>
                </div>
                AI đang xử lý...
              </div>
            )} */}
            <div ref={messagesEndRef} />
          </div>
        </div>

        <footer className="p-4 md:p-6 bg-white border-t border-gray-100 shrink-0">
          <div className="max-w-3xl mx-auto">
            <div className="flex gap-2 items-center bg-gray-50 p-2 rounded-2xl shadow-inner border border-gray-200">
              <button onClick={() => fileInputRef.current?.click()} className="p-2.5 text-gray-500 hover:text-indigo-600 hover:bg-white rounded-xl transition-all">
                <ImageIcon size={20} />
                <input type="file" ref={fileInputRef} className="hidden" accept="image/*" onChange={handleImageUpload} />
              </button>
              <input className="flex-1 bg-transparent outline-none px-2 text-gray-700 text-sm" placeholder="Nhập câu hỏi..." value={input} onChange={e => setInput(e.target.value)} onKeyDown={e => e.key === 'Enter' && handleSendText()} />
              <button onClick={handleSendText} disabled={!input.trim() || isTyping} className="bg-indigo-600 text-white p-2.5 rounded-xl hover:bg-indigo-700 disabled:opacity-30 transition-all shadow-md shrink-0">
                <Send size={18} />
              </button>
            </div>
            <p className="text-[10px] text-center text-gray-400 mt-3 font-medium opacity-70">Hỗ trợ mã LaTeX: $E = mc^2$</p>
          </div>
        </footer>
      </main>

      {zoomUrl && (
        <div className="fixed inset-0 z-[1000] bg-black/90 backdrop-blur-sm flex items-center justify-center p-4" onClick={() => setZoomUrl(null)}>
          <div className="relative max-w-5xl w-full h-full flex items-center justify-center">
            <img src={zoomUrl} className="max-w-full max-h-full object-contain rounded-lg shadow-2xl animate-in zoom-in-95 duration-300" alt="Zoom" />
            <button className="absolute top-4 right-4 p-2 bg-white/10 hover:bg-white/20 rounded-full text-white"><Plus size={24} className="rotate-45" /></button>
          </div>
        </div>
      )}
    </div>
  );
};

export default ChatInterface;