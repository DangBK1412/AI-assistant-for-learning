import React, { useEffect, useState } from 'react';
import { Bot, User, ThumbsUp, ThumbsDown, MessageSquare, Send, Search } from 'lucide-react';
import { useTypewriter } from '../../hooks/useTypewriter';
import MarkdownRenderer from '../MarkdownRenderer';
import type { Message } from './ChatType';

/* =======================
    Types
======================= */

interface ChatBubbleProps {
    msg: Message;
    onFeedback?: (messageId: number, type: 'up' | 'down', comment?: string) => void;
    onImageClick?: (url: string) => void; // call for zoom modal
    onQuizAnswer: (isCorrect: boolean) => void;
}

/* =======================
    Component
======================= */
const ChatBubble: React.FC<ChatBubbleProps> = ({ msg, onFeedback, onImageClick, onQuizAnswer }) => {
    const isUser = msg.sender === 'user';
    const [showComment, setShowComment] = useState(false);
    const [comment, setComment] = useState('');
    const [voted, setVoted] = useState<'up' | 'down' | null>(null);
    const [selectedOption, setSelectedOption] = useState<number | null>(null);

    const shouldAnimate = !isUser && msg.isStreaming;
    const animatedText = useTypewriter(msg.text ?? '', 10, shouldAnimate || false);

    const handleVote = (type: 'up' | 'down') => {
        setVoted(type);
        if (type === 'down') setShowComment(true); // comment on downvote
        if (onFeedback) onFeedback(msg.id, type);
    };

    useEffect(() => {
        setSelectedOption(null);
    }, [msg.id]);

    const submitComment = () => {
        if (!comment.trim()) return;
        if (onFeedback) onFeedback(msg.id, voted || 'up', comment);
        setShowComment(false);
        setComment('');
        alert("Cảm ơn góp ý của bạn!"); // should change to use toast
    };

    return (
        <div className={`flex ${isUser ? 'justify-end' : 'justify-start'} animate-in fade-in duration-300 group`}>
            <div className={`flex gap-3 max-w-[85%] ${isUser ? 'flex-row-reverse' : 'flex-row'}`}>

                {/* Avatar */}
                <div className={`w-8 h-8 rounded-full flex items-center justify-center flex-shrink-0 shadow-sm ${isUser ? 'bg-indigo-600 text-white' : 'bg-green-600 text-white'
                    }`}>
                    {isUser ? <User size={16} /> : <Bot size={16} />}
                </div>

                {/* Main Content Area */}
                <div className="flex flex-col gap-2">
                    {/* Bubble Content */}
                    <div className={`p-3 rounded-2xl shadow-sm ${isUser
                        ? 'bg-indigo-600 text-white rounded-tr-none'
                        : 'bg-white text-gray-800 border border-gray-200 rounded-tl-none'
                        }`}>
                        {/* --- Image load --- */}
                        {msg.imageUrl && (
                            <div
                                className="relative mb-3 rounded-lg overflow-hidden border border-black/5 bg-gray-50 shadow-inner group/img cursor-zoom-in"
                                onClick={() => onImageClick?.(msg.imageUrl!)}
                            >
                                <img
                                    src={msg.imageUrl}
                                    alt="Math problem"
                                    loading="lazy"
                                    className={`max-w-full h-auto max-h-72 object-contain transition-all duration-500 ${msg.isOptimistic ? 'blur-sm grayscale' : 'blur-0 grayscale-0'
                                        }`}
                                />

                                {/* Loading image */}
                                {msg.isOptimistic && (
                                    <div className="absolute inset-0 flex items-center justify-center bg-black/10">
                                        <div className="w-6 h-6 border-2 border-white border-t-transparent rounded-full animate-spin"></div>
                                    </div>
                                )}

                                {/* Overlay when hover */}
                                {!msg.isOptimistic && (
                                    <div className="absolute inset-0 bg-black/0 group-hover/img:bg-black/10 transition-colors flex items-center justify-center">
                                        <div className="opacity-0 group-hover/img:opacity-100 bg-white/20 backdrop-blur-md p-2 rounded-full text-white transition-opacity">
                                            <Search size={18} />
                                        </div>
                                    </div>
                                )}
                            </div>
                        )}


                        {/* 2. Render Text (text only) */}
                        {(animatedText || msg.text) && (
                            <div className={msg.imageUrl ? "mt-2" : ""}>
                                <MarkdownRenderer content={animatedText || msg.text || ''} />
                            </div>
                        )}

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

                        {/* HIỂN THỊ CÂU HỎI TRẮC NGHIỆM NẾU CÓ */}
                        {msg.quizData && (
                            <div className="mt-4 space-y-2 border-t border-gray-100 pt-4">
                                <p className="font-bold text-sm text-gray-700 mb-3">Chọn đáp án đúng:</p>
                                {msg.quizData.options.map((option, idx) => (
                                    <button
                                        key={idx}
                                        onClick={() => {
                                            setSelectedOption(idx);
                                            // Fire the callback to notify the parent
                                            const isCorrect = idx === msg.quizData?.correctAnswer;
                                            onQuizAnswer(isCorrect);
                                        }
                                        }
                                        disabled={selectedOption !== null}
                                        className={`w-full text-left p-3 rounded-xl border text-sm transition-all flex items-center gap-3
                                            ${selectedOption === null ? 'hover:bg-indigo-50 border-gray-200' :
                                                idx === msg.quizData?.correctAnswer ? 'bg-green-50 border-green-500 text-green-700' :
                                                    selectedOption === idx ? 'bg-red-50 border-red-500 text-red-700' : 'bg-gray-50 border-gray-100 opacity-60'}
                                        `}
                                    >
                                        <span className={`w-6 h-6 rounded-full flex items-center justify-center shrink-0 border ${selectedOption === idx ? 'bg-current border-transparent text-white' : 'border-gray-300'}`}>
                                            {String.fromCharCode(65 + idx)}
                                        </span>
                                        {option}
                                    </button>
                                ))}

                                {selectedOption !== null && msg.quizData.explanation && (
                                    <div className="mt-3 p-3 bg-blue-50 rounded-lg text-xs text-blue-800 animate-in slide-in-from-bottom-2">
                                        <span className="font-bold">Giải thích: </span>
                                        {msg.quizData.explanation}
                                    </div>
                                )}
                            </div>
                        )}
                    </div>

                    {/* Feedback Actions (Bot only) */}
                    {!isUser && (
                        <div className="flex flex-col gap-2">
                            <div className="flex items-center gap-4 ml-1">
                                <button
                                    onClick={() => handleVote('up')}
                                    className={`flex items-center gap-1 text-[11px] font-medium transition-colors ${voted === 'up' ? 'text-green-600' : 'text-gray-400 hover:text-green-500'
                                        }`}
                                >
                                    <ThumbsUp size={14} /> Hữu ích
                                </button>
                                <button
                                    onClick={() => handleVote('down')}
                                    className={`flex items-center gap-1 text-[11px] font-medium transition-colors ${voted === 'down' ? 'text-red-600' : 'text-gray-400 hover:text-red-500'
                                        }`}
                                >
                                    <ThumbsDown size={14} /> Chưa đúng
                                </button>
                                <button
                                    onClick={() => setShowComment(!showComment)}
                                    className={`flex items-center gap-1 text-[11px] font-medium transition-colors ${showComment ? 'text-indigo-600' : 'text-gray-400 hover:text-indigo-500'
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