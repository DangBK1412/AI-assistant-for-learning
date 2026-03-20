import { useState, useEffect } from 'react';

export const useTypewriter = (text: string, speed: number = 10, active: boolean = false) => {
  const [displayedText, setDisplayedText] = useState('');

  useEffect(() => {
    // Nếu không kích hoạt hiệu ứng (tin nhắn cũ), hiển thị toàn bộ text ngay lập tức
    if (!active) {
      setDisplayedText(text);
      return;
    }

    setDisplayedText('');
    let i = 0;
    const timer = setInterval(() => {
      setDisplayedText((prev) => prev + text.charAt(i));
      i++;
      if (i >= text.length) {
        clearInterval(timer);
      }
    }, speed);

    return () => clearInterval(timer);
  }, [text, speed, active]);

  return displayedText;
};