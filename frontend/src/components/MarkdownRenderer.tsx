import React, { memo } from 'react';
import ReactMarkdown from 'react-markdown';
import remarkMath from 'remark-math';
import rehypeKatex from 'rehype-katex';
import rehypeRaw from 'rehype-raw';
import 'katex/dist/katex.min.css';

interface Props {
  content: string;
}

const MarkdownRenderer: React.FC<Props> = ({ content }) => {
  const formatContent = (text: string) => {
  if (!text) return '';
  
  return text
    // 1. Ép các dấu $ bị AI xuống dòng quay trở lại cùng 1 dòng với nội dung
    .replace(/\n\s*\$\s*\n/g, ' $ ') 
    .replace(/\$\s*\n/g, '$ ')
    .replace(/\n\s*\$/g, ' $')
    
    // 2. Chuyển đổi các ký hiệu toán học thay thế về chuẩn $
    .replace(/\\\(/g, '$')
    .replace(/\\\)/g, '$')
    .replace(/\\\[/g, '\n$$\n')
    .replace(/\\\]/g, '\n$$\n')

    // 3. Đảm bảo khối $$ luôn có dòng trống bao quanh để remark-math nhận diện đúng
    // Nhưng chỉ áp dụng cho $$, không áp dụng cho $ đơn
    .replace(/(?<!\$)\$\$(?!\$)/g, '\n$$\n'); 
};

  return (
    <div className="prose prose-sm max-w-none break-words text-inherit overflow-x-auto">
      <ReactMarkdown
        remarkPlugins={[[remarkMath, { singleDollarTextMath: true }]]}
        rehypePlugins={[
          [rehypeKatex, { 
            throwOnError: false, // Không hiện lỗi đỏ chói khi LaTeX sai
            strict: false        // Bỏ qua các lệnh KaTeX không hiểu thay vì crash
          }],
          rehypeRaw
        ]}
      >
        {formatContent(content)}
      </ReactMarkdown>
    </div>
  );
};

export default memo(MarkdownRenderer);