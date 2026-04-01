import React, { useEffect, useRef, useState } from 'react';
import { Bot, User, ThumbsUp, ThumbsDown, MessageSquare, Send } from 'lucide-react';
import { useTypewriter } from '../../hooks/useTypewriter';
import MarkdownRenderer from '../MarkdownRenderer';
import type { Message } from './ChatType';
import { feedbackService } from '../../services/ai_feedback';

interface ChatBubbleProps {
    msg: Message;
    onFeedback?: (messageId: number, type: 'up' | 'down', comment?: string) => void;
    onImageClick?: (url: string) => void;
    onQuizAnswer: (isCorrect: boolean) => void;
    isLoading?: boolean;
}

const ChatBubble: React.FC<ChatBubbleProps> = ({ msg, onFeedback, onImageClick, onQuizAnswer, isLoading }) => {
    const isUser = msg.sender === 'user';
    const [showComment, setShowComment] = useState(false);
    const [comment, setComment] = useState('');
    const [voted, setVoted] = useState<'up' | 'down' | null>(null);
    const [selectedOption, setSelectedOption] = useState<number | null>(null);
    
    const wasStreamingRef = useRef(msg.isStreaming);
    const [hasAnimated, setHasAnimated] = useState(false);

    // Xử lý hiệu ứng máy đánh chữ
    if (msg.isStreaming && !wasStreamingRef.current) {
        wasStreamingRef.current = true;
    }
    const shouldAnimate = !isUser && !msg.isStreaming && !hasAnimated && wasStreamingRef.current && !voted;
    const animatedText = useTypewriter(msg.text ?? '', 10, shouldAnimate);

    useEffect(() => {
        if (!wasStreamingRef.current && !isUser) setHasAnimated(true);
        if (animatedText === msg.text && msg.text !== '') setHasAnimated(true);
    }, [animatedText, msg.text, isUser]);

    const displayContent = msg.isStreaming ? msg.text : (hasAnimated ? msg.text : animatedText);

    // --- LOGIC FEEDBACK MỚI ---
    
    const handleVote = async (type: 'up' | 'down') => {
        if (voted === type) return; // Tránh gửi trùng
        
        setVoted(type);
        setHasAnimated(true); 

        // Nếu là "Hữu ích" (up), chúng ta có thể gửi feedback ngay lập tức với comment mặc định
        if (type === 'up') {
            try {
                await feedbackService.submitFeedback({
                    message_id: msg.id,
                    feedback_category: 'other',
                    rating: 5,
                    comment: 'User liked this response'
                });
            } catch (err) {
                console.error("Failed to submit positive feedback", err);
            }
        } else {
            // Nếu là "Chưa đúng" (down), hiện form comment để user nhập lý do
            setShowComment(true);
        }

        // Vẫn gọi callback props nếu có để component cha cập nhật UI local
        if (onFeedback) onFeedback(msg.id, type);
    };

    const submitComment = async () => {
        if (!comment.trim()) return;

        try {
            // Map category dựa trên trạng thái vote
            const category = voted === 'down' ? 'inaccurate' : 'other';
            const rating = voted === 'down' ? 1 : 5;

            await feedbackService.submitFeedback({
                message_id: msg.id,
                feedback_category: category,
                rating: rating,
                comment: comment.trim()
            });

            setShowComment(false);
            setComment('');
            alert("Cảm ơn góp ý của bạn!");
            
            if (onFeedback) onFeedback(msg.id, voted || 'up', comment);
        } catch (err) {
            console.error("Failed to submit feedback comment", err);
            alert("Không thể gửi góp ý, vui lòng thử lại sau.");
        }
    };

    // --- GIỮ NGUYÊN PHẦN RENDER UI BÊN DƯỚI ---
    return (
        <div className={`flex ${isUser ? 'justify-end' : 'justify-start'} animate-in fade-in duration-300 group mb-6`}>
            <div className={`flex gap-3 max-w-[85%] ${isUser ? 'flex-row-reverse' : 'flex-row'}`}>
                
                <div className={`w-8 h-8 rounded-full flex items-center justify-center flex-shrink-0 shadow-sm ${isUser ? 'bg-indigo-600 text-white' : 'bg-green-600 text-white'}`}>
                    {isUser ? <User size={16} /> : <Bot size={16} />}
                </div>

                <div className="flex flex-col gap-2">
                    <div className={`p-3 rounded-2xl shadow-sm ${isUser ? 'bg-indigo-600 text-white rounded-tr-none' : 'bg-white text-gray-800 border border-gray-200 rounded-tl-none'}`}>
                        
                        {msg.imageUrl && (
                            <div className="relative mb-3 rounded-lg overflow-hidden border border-black/5 cursor-zoom-in" onClick={() => onImageClick?.(msg.imageUrl!)}>
                                <img src={msg.imageUrl} className={`max-w-full h-auto max-h-72 object-contain transition-all duration-500 ${msg.isOptimistic ? 'blur-sm grayscale' : 'blur-0'}`} alt="problem" />
                                {msg.isOptimistic && (
                                    <div className="absolute inset-0 flex items-center justify-center bg-black/10">
                                        <div className="w-6 h-6 border-2 border-white border-t-transparent rounded-full animate-spin"></div>
                                    </div>
                                )}
                            </div>
                        )}

                        <div className="overflow-x-auto">
                            {isLoading && !msg.text ? (
                                <div className="flex items-center gap-2 py-1 px-2 text-indigo-500 font-medium text-sm">
                                    <div className="w-4 h-4 border-2 border-indigo-500 border-t-transparent rounded-full animate-spin"></div>
                                    <span>AI đang suy nghĩ...</span>
                                </div>
                            ) : (
                                <MarkdownRenderer content={displayContent || ''} />
                            )}
                        </div>

                        {!isUser && msg.steps && !msg.isStreaming && (
                            <div className="mt-4 space-y-3 border-t border-gray-100 pt-4">
                                {msg.steps.map((step, idx) => (
                                    <div key={idx} className="bg-gray-50 p-3 rounded-lg border border-gray-100">
                                        <h4 className="font-bold text-xs text-indigo-600 uppercase mb-1">{step.title}</h4>
                                        <MarkdownRenderer content={step.content} />
                                        {step.formula && (
                                            <div className="mt-2 bg-white p-2 rounded border border-gray-200 flex justify-center overflow-x-auto">
                                                <MarkdownRenderer content={`$$${step.formula}$$`} />
                                            </div>
                                        )}
                                    </div>
                                ))}
                            </div>
                        )}

                        {msg.quizData && !msg.isStreaming && (
                            <div className="mt-4 space-y-2 border-t border-gray-100 pt-4">
                                <p className="font-bold text-sm text-gray-700 mb-3">Chọn đáp án đúng:</p>
                                {msg.quizData.options.map((option, idx) => (
                                    <button
                                        key={idx}
                                        onClick={() => {
                                            setSelectedOption(idx);
                                            onQuizAnswer(idx === msg.quizData?.correctAnswer);
                                        }}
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
                                    <div className="mt-3 p-3 bg-blue-50 rounded-lg text-xs text-blue-800">
                                        <span className="font-bold">Giải thích: </span>{msg.quizData.explanation}
                                    </div>
                                )}
                            </div>
                        )}
                    </div>

                    {!isUser && !msg.isStreaming && (
                        <div className="flex flex-col gap-2">
                            <div className="flex items-center gap-4 ml-1">
                                <button onClick={() => handleVote('up')} className={`flex items-center gap-1 text-[11px] font-medium ${voted === 'up' ? 'text-green-600' : 'text-gray-400 hover:text-green-500'}`}>
                                    <ThumbsUp size={14} /> Hữu ích
                                </button>
                                <button onClick={() => handleVote('down')} className={`flex items-center gap-1 text-[11px] font-medium ${voted === 'down' ? 'text-red-600' : 'text-gray-400 hover:text-red-500'}`}>
                                    <ThumbsDown size={14} /> Chưa đúng
                                </button>
                                <button onClick={() => setShowComment(!showComment)} className={`flex items-center gap-1 text-[11px] font-medium ${showComment ? 'text-indigo-600' : 'text-gray-400 hover:text-indigo-500'}`}>
                                    <MessageSquare size={14} /> Góp ý
                                </button>
                            </div>
                            {showComment && (
                                <div className="flex items-center gap-2 bg-white border border-indigo-100 p-1.5 rounded-xl shadow-sm">
                                    <input type="text" placeholder="Góp ý..." className="flex-1 text-xs outline-none px-2 text-gray-600" value={comment} onChange={(e) => setComment(e.target.value)} onKeyDown={(e) => e.key === 'Enter' && submitComment()} />
                                    <button onClick={submitComment} disabled={!comment.trim()} className="p-1.5 bg-indigo-600 text-white rounded-lg"><Send size={12} /></button>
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