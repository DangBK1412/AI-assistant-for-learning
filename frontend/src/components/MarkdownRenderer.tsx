import React from 'react';
import ReactMarkdown from 'react-markdown';
import remarkMath from 'remark-math';
import rehypeKatex from 'rehype-katex';
import rehypeRaw from 'rehype-raw';
import 'katex/dist/katex.min.css';

interface Props {
  content: string;
}

const MarkdownRenderer: React.FC<Props> = ({ content }) => {
  // Hàm xử lý chuỗi trước khi đưa vào bộ render
  const formatContent = (text: string) => {
    if (!text) return '';
    return text
      // Thay thế các ký tự xuống dòng giả từ JSON (nếu có)
      .replace(/\\n/g, '\n')
      // Đảm bảo khoảng cách chuẩn cho các khối $$ công thức $$
      .replace(/\s?\$\$\s?/g, '\n$$\n');
  };

  return (
    <div className="prose prose-sm max-w-none break-words text-inherit overflow-x-auto overflow-y-hidden">
      <ReactMarkdown
        remarkPlugins={[remarkMath]}
        rehypePlugins={[rehypeKatex, rehypeRaw]}
      >
        {formatContent(content)} 
      </ReactMarkdown>
    </div>
  );
};

export default MarkdownRenderer;