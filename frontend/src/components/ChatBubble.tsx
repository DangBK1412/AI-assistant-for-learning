import React from 'react';
import { Bot, User } from 'lucide-react';
import { useTypewriter } from '../hooks/useTypewriter';
import MarkdownRenderer from './MarkdownRenderer';

type StepItem = {
    title: string;
    content: string;
    formula?: string;
};

interface Message {
    sender: 'user' | 'bot';
    text: string;
    steps?: StepItem[] | null;
    isStreaming?: boolean;
}

const ChatBubble: React.FC<{ msg: Message }> = ({ msg }) => {
    // 1. Khai báo isUser TRƯỚC
    const isUser = msg.sender === 'user';

    // 2. Sử dụng isUser để tính toán cho logic Typewriter
    // Chỉ chạy hiệu ứng typewriter nếu là tin nhắn bot (không phải user) và đang streaming
    const shouldAnimate = !isUser && msg.isStreaming;
    const animatedText = useTypewriter(msg.text, 10, shouldAnimate || false);

    return (
        <div className={`flex ${isUser ? 'justify-end' : 'justify-start'} animate-in fade-in duration-300`}>
            <div className={`flex gap-3 max-w-[85%] ${isUser ? 'flex-row-reverse' : 'flex-row'}`}>
                {/* Avatar */}
                <div className={`w-8 h-8 rounded-full flex items-center justify-center flex-shrink-0 shadow-sm ${
                    isUser ? 'bg-indigo-600 text-white' : 'bg-green-600 text-white'
                }`}>
                    {isUser ? <User size={16} /> : <Bot size={16} />}
                </div>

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
            </div>
        </div>
    );
};

export default ChatBubble;