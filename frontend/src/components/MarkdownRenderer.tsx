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
    // 1. Chỉ gộp dòng nếu dấu $ nằm trơ trọi giữa 2 dòng
    .replace(/\n\s*\$\s*\n/g, ' $ ') 
    
    // 2. Chuyển đổi ký hiệu chuẩn, nhưng thêm dấu cách để tránh dính chữ
    .replace(/\\\(/g, ' $ ')
    .replace(/\\\)/g, ' $ ')
    .replace(/\\\[/g, '\n\n$$\n')
    .replace(/\\\]/g, '\n$$\n\n')

    // 3. Quan trọng: Đảm bảo Unicode được gộp lại trước khi Render
    .normalize('NFC'); 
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