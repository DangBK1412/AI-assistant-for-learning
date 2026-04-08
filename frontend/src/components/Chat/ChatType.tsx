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
    timestamp?: Date;
    text?: string;
    imageUrl?: string;
    isOptimistic?: boolean;
    steps?: StepItem[] | null;
    isStreaming?: boolean;
    quizData?: {
        question: string;
        options: string[];
        correctAnswer: number;
        explanation?: string;
    };
}

