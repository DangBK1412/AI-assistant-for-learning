export interface ChatSession {
    id: string;
    title: string;
    timestamp: Date;
    mode: 'chat' | 'quiz';
}

type StepItem = {
    title: string;
    content: string;
    formula?: string;
};

export interface Message {
    id: number;
    sender: 'user' | 'bot';
    timestamp?: Date; // Thêm thời gian cho mỗi tin nhắn
    text?: string;
    imageUrl?: string;
    isOptimistic?: boolean;
    steps?: StepItem[] | null;
    isStreaming?: boolean;
    quizData?: {
        question: string;
        options: string[];
        correctAnswer: number; // Nên bắt buộc để logic hiển thị màu sắc hoạt động
        explanation?: string;
    };
}

