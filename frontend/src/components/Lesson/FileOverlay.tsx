import React from 'react';
import { X, Download, FileWarning } from 'lucide-react';

interface FileOverlayProps {
  url: string;
  title: string;
  onClose: () => void;
}

const FileOverlay: React.FC<FileOverlayProps> = ({ url, title, onClose }) => {
  // check available extenstion
  const isOfficeDoc = /\.(doc|docx|xls|xlsx)$/i.test(title);

  return (
    <div className="fixed inset-0 z-[100] flex items-center justify-center p-4 md:p-10">
      {/* Backdrop */}
      <div 
        className="absolute inset-0 bg-black/60 backdrop-blur-sm transition-opacity" 
        onClick={onClose} 
      />
      
      {/* Modal Content */}
      <div className="relative bg-white w-full h-full max-w-6xl rounded-2xl shadow-2xl flex flex-col overflow-hidden animate-in fade-in zoom-in duration-300">
        
        {/* Header */}
        <div className="flex items-center justify-between p-4 border-b bg-white">
          <div className="flex flex-col">
            <h3 className="font-bold text-gray-800 truncate max-w-[200px] md:max-w-md">
              {title}
            </h3>
            <span className="text-xs text-gray-500">Chế độ xem tài liệu</span>
          </div>
          
          <div className="flex items-center gap-2">
            <a 
              href={url} 
              download={title}
              className="p-2 hover:bg-indigo-50 text-indigo-600 rounded-full transition-colors"
              title="Tải xuống"
            >
              <Download size={20} />
            </a>
            <button 
              onClick={onClose}
              className="p-2 hover:bg-red-50 text-gray-500 hover:text-red-500 rounded-full transition-colors"
            >
              <X size={24} />
            </button>
          </div>
        </div>

        {/* Body */}
        <div className="flex-1 bg-gray-50 flex items-center justify-center">
          {isOfficeDoc ? (
            <div className="text-center p-8 bg-white rounded-xl shadow-sm border border-gray-200 max-w-sm">
              <FileWarning size={48} className="mx-auto text-amber-500 mb-4" />
              <h4 className="font-bold text-gray-800 mb-2">Không thể xem trực tiếp</h4>
              <p className="text-sm text-gray-600 mb-6">
                Định dạng file Word/Excel không hỗ trợ xem nhanh. Vui lòng tải về máy để xem nội dung.
              </p>
              <a 
                href={url} 
                download={title}
                className="inline-flex items-center gap-2 bg-indigo-600 text-white px-6 py-2 rounded-lg font-semibold hover:bg-indigo-700 transition-all"
              >
                <Download size={18} /> Tải xuống ngay
              </a>
            </div>
          ) : (
            <iframe 
              src={`${url}#toolbar=0`} // #toolbar=0 để ẩn thanh công cụ mặc định nếu là PDF
              className="w-full h-full border-none" 
              title="File Viewer"
            />
          )}
        </div>
      </div>
    </div>
  );
};

export default FileOverlay;