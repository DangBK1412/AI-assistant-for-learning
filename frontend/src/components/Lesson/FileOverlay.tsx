import React, { useEffect, useMemo, useCallback } from 'react';
import { X, Download, FileWarning } from 'lucide-react';

interface FileOverlayProps {
  url: string;
  title: string;
  contentType?: string;
  onClose: () => void;
}

const FileOverlay: React.FC<FileOverlayProps> = ({ url, title, contentType, onClose }) => {

  const fileType = useMemo(() => {
    const type = contentType?.toLowerCase().trim() || '';

    const isPDF = type.includes('pdf');

    const isWord = type.includes('word') || type.includes('officedocument.wordprocessingml');
    const isExcel = type.includes('sheet') || type.includes('ms-excel') || type.includes('officedocument.spreadsheetml');
    const isPPT = type.includes('presentation') || type.includes('officedocument.presentationml');

    const isOffice = isWord || isExcel || isPPT;

    return {
      isOffice,
      isPDF,
      ext: isWord ? '.docx' : isExcel ? '.xlsx' : isPPT ? '.pptx' : ''
    };
  }, [contentType]);

  const handleDownload = useCallback(() => {
    const link = document.createElement('a');
    link.href = url; // Blob URL from URL.createObjectURL(blob)

    const finalFileName = title.includes('.') ? title : `${title}${fileType.ext}`;
    link.setAttribute('download', finalFileName);

    document.body.appendChild(link);
    link.click();

    document.body.removeChild(link);
  }, [url, title, fileType.ext]);

  useEffect(() => {
    if (fileType.isOffice) {
      const link = document.createElement('a');
      link.href = url;
      link.download = title.includes('.') ? title : `${title}${fileType.ext}`;
      document.body.appendChild(link);
      link.click();
      document.body.removeChild(link);
      onClose();
    }
  }, [fileType.isOffice, url, title, fileType.ext, onClose]);

  if (fileType.isOffice) return null;

  return (
    <div className="fixed inset-0 z-[1000] flex items-center justify-center p-4 md:p-10">
      <div className="absolute inset-0 bg-black/70 backdrop-blur-sm" onClick={onClose} />

      <div className="relative bg-white w-full h-full rounded-2xl overflow-hidden flex flex-col shadow-2xl animate-in zoom-in-95 duration-300">

        {/* Header Custom */}
        <div className="p-4 border-b flex justify-between items-center bg-white z-[20] shadow-sm">
          <div className="flex flex-col">
            <span className="font-bold text-gray-800 truncate max-w-[200px] md:max-w-md">{title}</span>
            <span className="text-[10px] text-indigo-500 font-bold uppercase tracking-widest">
              {fileType.isPDF ? 'Chế độ xem tài liệu' : 'Tệp tin'}
            </span>
          </div>
          <div className="flex items-center gap-2">
            <button onClick={handleDownload} className="flex items-center gap-2 px-3 py-1.5 bg-gray-100 hover:bg-gray-200 text-gray-700 rounded-lg text-xs font-bold transition-all">
              <Download size={16} /> <span className="hidden sm:inline">Tải về</span>
            </button>
            <button onClick={onClose} className="p-2 hover:bg-red-50 hover:text-red-500 rounded-full text-gray-500 transition-all">
              <X size={20} />
            </button>
          </div>
        </div>

        <div className="flex-1 bg-gray-200 relative overflow-hidden">
          {fileType.isPDF ? (
            <div className="w-full h-full relative overflow-hidden bg-[#525659]">
              {/* currently using trick to hide uuid - may need fix in future if i have time */}
              <iframe
                src={`${url}#toolbar=0&navpanes=0&scrollbar=1`}
                className="absolute top-[-52px] left-0 w-full h-[calc(100%+52px)] border-none bg-white"
                title="PDF Viewer"
              />
              <div className="absolute top-0 left-0 w-full h-1 bg-white z-10" />
            </div>
          ) : (
            <div className="flex flex-col items-center justify-center h-full space-y-4 bg-white">
              <FileWarning size={64} className="text-gray-300" />
              <div className="text-center">
                <p className="text-gray-800 font-bold">Không thể xem trực tiếp</p>
                <p className="text-gray-500 text-sm">Định dạng {contentType} cần được tải về</p>
              </div>
              <button onClick={handleDownload} className="bg-indigo-600 text-white px-8 py-3 rounded-xl font-bold shadow-lg hover:bg-indigo-700 transition-all">
                Tải xuống ngay
              </button>
            </div>
          )}
        </div>
      </div>
    </div>
  );
};

export default FileOverlay;