import {
    File as FileIconDefault,
    BookText,
    FileText
} from 'lucide-react';

export const getFileIcon = (fileName: string | undefined | null) => {
    // 1. Kiểm tra nếu fileName không tồn tại
    if (!fileName || typeof fileName !== 'string') {
        return {
            icon: <FileIconDefault size={24} />,
            color: 'text-gray-400',
            bgColor: 'bg-gray-50',
            label: 'N/A'
        };
    }

    // 2. Nếu có fileName, tiến hành split an toàn
    const extension = fileName.split('.').pop()?.toLowerCase();

    switch (extension) {
        case 'pdf':
            return {
                icon: <BookText size={24} />,
                color: 'text-red-500',
                bgColor: 'bg-red-50',
                label: 'PDF Document'
            };

        case 'doc':
        case 'docx':
            return {
                icon: <FileText size={24} />,
                color: 'text-blue-600',
                bgColor: 'bg-blue-50',
                label: 'Word Document'
            };
        default:
            return {
                icon: <FileIconDefault size={24} />,
                color: 'text-gray-500',
                bgColor: 'bg-gray-50',
                label: 'Tài liệu'
            };
    }
};