import React, { memo, useMemo } from 'react';
import ReactMarkdown from 'react-markdown';
import remarkMath from 'remark-math';
import rehypeKatex from 'rehype-katex';
import 'katex/dist/katex.min.css';

interface Props {
  content: string;
}

const removeDuplicateText = (text: string): string => {
  const parts = text.split(/(\$\$[\s\S]*?\$\$|\$[^$]*?\$)/g);
  return parts.map((part, i) => {
    if (i % 2 === 1) return part; // LaTeX block — giữ nguyên
    return part.replace(/(.{10,}?)\1+/g, '$1');
  }).join('');
};

const formatContent = (text: string): string => {
  if (!text) return '';
  let result = text;

  // Bước 1: Fix \text{} sai cú pháp từ model nhỏ
  result = result.replace(/\\text\{([^}]*?)\)/g, '\\text{$1}');
  result = result.replace(/\\text\{([^}]*?)\}\s+x\s+/g, '\\text{$1} \\times ');

  // Bước 2: Chuẩn hóa display block \[...\] → $$ ... $$
  result = result.replace(/\\\[\s*([\s\S]*?)\s*\\\]/g, '\n$$\n$1\n$$\n');

  // Bước 3: Chuẩn hóa inline \(...\) → $...$
  result = result.replace(/\\\(\s*([\s\S]*?)\s*\\\)/g, '$$$1$$');

  // Bước 4: Xử lý duplicate text (chỉ ngoài LaTeX block)
  result = removeDuplicateText(result);

  // Bước 5: Wrap \begin{}...\end{} nếu chưa có $$ bao quanh
  result = result.replace(
    /(\\begin\{[a-z]+\*?\}[\s\S]*?\\end\{[a-z]+\*?\})/g,
    (match, _p1, offset, str) => {
      const before = str.slice(Math.max(0, offset - 4), offset);
      const after = str.slice(offset + match.length, offset + match.length + 4);
      if (before.includes('$$') || after.includes('$$')) return match;
      return `\n$$\n${match}\n$$\n`;
    }
  );

  // Bước 6: Dọn $$ rỗng
  result = result.replace(/\$\$\s*\$\$/g, '');

  // Bước 7: Chuẩn hóa Unicode tiếng Việt
  result = result.normalize('NFC');

  return result;
};

const MarkdownRenderer: React.FC<Props> = ({ content }) => {
  const formatted = useMemo(() => formatContent(content), [content]);

  return (
    <div className="prose prose-sm max-w-none break-words text-inherit overflow-x-auto selection:bg-blue-100">
      <ReactMarkdown
        remarkPlugins={[remarkMath]}
        rehypePlugins={[
          [
            rehypeKatex,
            {
              throwOnError: false,
              strict: false,
              trust: true,
              macros: {
                '\\R': '\\mathbb{R}',
                '\\N': '\\mathbb{N}',
                '\\Z': '\\mathbb{Z}',
                '\\vt': '\\overrightarrow',
              },
            },
          ],
        ]}
        components={{
          a: ({ node, ...props }) => (
            <a target="_blank" rel="noopener noreferrer" {...props} />
          ),
          p: ({ node, ...props }) => (
            <p className="mb-2 last:mb-0 leading-relaxed" {...props} />
          ),
          table: ({ node, ...props }) => (
            <div className="overflow-x-auto border rounded-lg my-2">
              <table className="min-w-full divide-y divide-gray-200" {...props} />
            </div>
          ),
          code: ({ node, className, children, ...props }) => {
            const isInline = !className;
            return isInline ? (
              <code className="bg-gray-100 px-1 rounded text-sm font-mono" {...props}>
                {children}
              </code>
            ) : (
              <pre className="bg-gray-900 text-gray-100 p-3 rounded-lg overflow-x-auto text-sm">
                <code {...props}>{children}</code>
              </pre>
            );
          },
        }}
      >
        {formatted}
      </ReactMarkdown>
    </div>
  );
};

export default memo(MarkdownRenderer);