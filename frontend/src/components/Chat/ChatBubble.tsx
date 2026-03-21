import React, { useState } from 'react';
import { Bot, User, ThumbsUp, ThumbsDown, MessageSquare, Send } from 'lucide-react';
import { useTypewriter } from '../../hooks/useTypewriter';
import MarkdownRenderer from '../MarkdownRenderer';

/* =======================
    Types
======================= */
type StepItem = {
    title: string;
    content: string;
    formula?: string;
};

interface Message {
    id: number; // Thêm ID để định danh tin nhắn khi gửi feedback
    sender: 'user' | 'bot';
    text: string;
    steps?: StepItem[] | null;
    isStreaming?: boolean;
}

interface ChatBubbleProps {
    msg: Message;
    onFeedback?: (messageId: number, type: 'up' | 'down', comment?: string) => void;
}

/* =======================
    Component
======================= */
const ChatBubble: React.FC<ChatBubbleProps> = ({ msg, onFeedback }) => {
    const isUser = msg.sender === 'user';
    const [showComment, setShowComment] = useState(false);
    const [comment, setComment] = useState('');
    const [voted, setVoted] = useState<'up' | 'down' | null>(null);

    // Logic Typewriter
    const shouldAnimate = !isUser && msg.isStreaming;
    const animatedText = useTypewriter(msg.text, 10, shouldAnimate || false);

    // Xử lý vote nhanh
    const handleVote = (type: 'up' | 'down') => {
        setVoted(type);
        if (type === 'down') setShowComment(true); // Gợi ý nhập cmt khi downvote
        if (onFeedback) onFeedback(msg.id, type);
    };

    // Xử lý gửi bình luận
    const submitComment = () => {
        if (!comment.trim()) return;
        if (onFeedback) onFeedback(msg.id, voted || 'up', comment);
        setShowComment(false);
        setComment('');
        alert("Cảm ơn góp ý của bạn!"); // Có thể thay bằng Toast
    };

    return (
        <div className={`flex ${isUser ? 'justify-end' : 'justify-start'} animate-in fade-in duration-300 group`}>
            <div className={`flex gap-3 max-w-[85%] ${isUser ? 'flex-row-reverse' : 'flex-row'}`}>
                
                {/* Avatar */}
                <div className={`w-8 h-8 rounded-full flex items-center justify-center flex-shrink-0 shadow-sm ${
                    isUser ? 'bg-indigo-600 text-white' : 'bg-green-600 text-white'
                }`}>
                    {isUser ? <User size={16} /> : <Bot size={16} />}
                </div>

                {/* Main Content Area */}
                <div className="flex flex-col gap-2">
                    {/* Bubble Content */}
                    <div className={`p-3 rounded-2xl shadow-sm ${
                        isUser
                            ? 'bg-indigo-600 text-white rounded-tr-none'
                            : 'bg-white text-gray-800 border border-gray-200 rounded-tl-none'
                    }`}>
                        <MarkdownRenderer content={animatedText} />

                        {/* Steps section */}
                        {!isUser && msg.steps && (
                            <div className="mt-4 space-y-3 border-t border-gray-100 pt-4">
                                {msg.steps.map((step, idx) => (
                                    <div key={idx} className="bg-gray-50 p-3 rounded-lg border border-gray-100">
                                        <h4 className="font-bold text-xs text-indigo-600 uppercase mb-1">
                                            {step.title}
                                        </h4>
                                        <MarkdownRenderer content={step.content} />

                                        {step.formula && (
                                            <div className="mt-2 bg-white p-2 rounded border border-gray-200 overflow-x-auto flex justify-center overflow-y-hidden">
                                                <MarkdownRenderer content={`$$${step.formula}$$`} />
                                            </div>
                                        )}
                                    </div>
                                ))}
                            </div>
                        )}
                    </div>

                    {/* Feedback Actions (Chỉ hiện cho Bot) */}
                    {!isUser && (
                        <div className="flex flex-col gap-2">
                            <div className="flex items-center gap-4 ml-1">
                                <button 
                                    onClick={() => handleVote('up')}
                                    className={`flex items-center gap-1 text-[11px] font-medium transition-colors ${
                                        voted === 'up' ? 'text-green-600' : 'text-gray-400 hover:text-green-500'
                                    }`}
                                >
                                    <ThumbsUp size={14} /> Hữu ích
                                </button>
                                <button 
                                    onClick={() => handleVote('down')}
                                    className={`flex items-center gap-1 text-[11px] font-medium transition-colors ${
                                        voted === 'down' ? 'text-red-600' : 'text-gray-400 hover:text-red-500'
                                    }`}
                                >
                                    <ThumbsDown size={14} /> Chưa đúng
                                </button>
                                <button 
                                    onClick={() => setShowComment(!showComment)}
                                    className={`flex items-center gap-1 text-[11px] font-medium transition-colors ${
                                        showComment ? 'text-indigo-600' : 'text-gray-400 hover:text-indigo-500'
                                    }`}
                                >
                                    <MessageSquare size={14} /> Góp ý
                                </button>
                            </div>

                            {/* Comment Input Overlay */}
                            {showComment && (
                                <div className="flex items-center gap-2 bg-white border border-indigo-100 p-1.5 rounded-xl shadow-sm animate-in slide-in-from-top-2">
                                    <input 
                                        type="text"
                                        placeholder="Để lại lời nhắn cho Admin..."
                                        className="flex-1 text-xs bg-transparent outline-none px-2 text-gray-600"
                                        value={comment}
                                        onChange={(e) => setComment(e.target.value)}
                                        onKeyDown={(e) => e.key === 'Enter' && submitComment()}
                                        autoFocus
                                    />
                                    <button 
                                        onClick={submitComment}
                                        disabled={!comment.trim()}
                                        className="p-1.5 bg-indigo-600 text-white rounded-lg hover:bg-indigo-700 disabled:opacity-30 transition-all"
                                    >
                                        <Send size={12} />
                                    </button>
                                </div>
                            )}
                        </div>
                    )}
                </div>
            </div>
        </div>
    );
};

export default ChatBubble;