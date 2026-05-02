import React, { memo, useMemo } from 'react';
import ReactMarkdown from 'react-markdown';
import remarkMath from 'remark-math';
import rehypeKatex from 'rehype-katex';
import 'katex/dist/katex.min.css';

interface Props {
  content: string;
}

// const removeDuplicateText = (text: string): string => {
//   const parts = text.split(/(\$\$[\s\S]*?\$\$|\$[^$]*?\$)/g);
//   return parts.map((part, i) => {
//     if (i % 2 === 1) return part;
//     return part.replace(/([a-zA-ZÀ-ỹ].{14,}?)\1+/g, '$1');
//   }).join('');
// };

const formatContent = (text: string): string => {
  if (!text) return '';
  let result = text;

  // 1. Fix \text{} sai cú pháp trước tiên
  result = result.replace(/\\text\{([^}]*?)\)/g, '\\text{$1}');
  result = result.replace(/\\text\{-\}/g, '-');

  // 2. Chuẩn hóa \[...\] → $$...$$
  result = result.replace(/\\\[\s*([\s\S]*?)\s*\\\]/g, '\n$$\n$1\n$$\n');

  // 3. Chuẩn hóa \(...\) → $...$ (inline, 1 dollar mỗi bên)
  result = result.replace(/\\\(\s*([\s\S]*?)\s*\\\)/g, '$$$1$');

  // 4. Wrap \begin{}...\end{} chưa có $$ — CHỈ 1 rule duy nhất, không lặp
  result = result.replace(
    /(?<!\$)\n?(\\begin\{(cases|align\*?|matrix|pmatrix|bmatrix|vmatrix|array)\}[\s\S]*?\\end\{\2\})\n?(?!\$)/g,
    '\n$$\n$1\n$$\n'
  );

  // 5. Dọn $$$$ hoặc $$ rỗng sinh ra do double-wrap
  result = result.replace(/\$\$\s*\$\$/g, '');
  result = result.replace(/\$\$\n\$\$/g, '');

  // 6. Đảm bảo ## có blank line trước và sau
  result = result.replace(/([^\n])\n?(#{1,2} )/g, '$1\n\n$2');
  result = result.replace(/(#{1,2}[^\n]+)\n([^\n#])/g, '$1\n\n$2');

  // 7. Fix # thừa cuối dòng
  result = result.replace(/[ \t]+#+\s*$/gm, '');

  // 8. Thêm space sau : nếu dính vào chữ (không áp dụng trong LaTeX)
  const parts = result.split(/(\$\$[\s\S]*?\$\$|\$[^$\n]*?\$)/g);
  result = parts.map((part, i) => {
    if (i % 2 === 1) return part; // LaTeX block → giữ nguyên
    return part.replace(/([^\s\d]):([^\s\n$\\/{])/g, '$1: $2');
  }).join('');

  // 9. Fix **bold:** dính vào text tiếp theo
  result = result.replace(/(\*\*[^*\n]+\*\*)([^\s\n*])/g, '$1 $2');

  // 10. Đảm bảo \begin{ có newline trước
  result = result.replace(/([^\n])(\\begin\{)/g, '$1\n\n$2');

  result = result.normalize('NFC');
  result = result.replace(/^---+\s*$/gm, '');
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
                '\\textbf': '\\boldsymbol',
                '\\textcolor': '\\color',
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