import React, { useState, useMemo, useEffect } from 'react';
import {
  AreaChart,
  Area,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
  ResponsiveContainer,
  Legend
} from 'recharts';
import { TrendingUp, Loader2, AlertCircle } from 'lucide-react';
import reportService from '../../services/report'; 

/* =======================
    Types & Interfaces
======================= */
interface ProgressData {
  name: string;
  score: number;
  completion: number;
}

type FilterType = '7days' | '1month' | '5months';

/* =======================
    Mock Data
======================= */
const mockDataSources: Record<FilterType, ProgressData[]> = {
  '7days': [
    { name: 'T2', score: 60, completion: 40 },
    { name: 'T3', score: 65, completion: 55 },
    { name: 'CN', score: 90, completion: 95 },
  ],
  '1month': [
    { name: 'Tuần 1', score: 55, completion: 45 },
    { name: 'Tuần 4', score: 88, completion: 92 },
  ],
  '5months': [
    { name: 'Tháng 11', score: 45, completion: 30 },
    { name: 'Tháng 3', score: 92, completion: 95 },
  ],
};

interface Props {
  studentId: number | string;
}

const StudentProgressChart: React.FC<Props> = ({ studentId }) => {
  const [filter, setFilter] = useState<FilterType>('5months');
  const [apiData, setApiData] = useState<Record<FilterType, ProgressData[]> | null>(null);
  const [isLoading, setIsLoading] = useState<boolean>(false);
  const [isError, setIsError] = useState<boolean>(false);

  useEffect(() => {
    if (!studentId) return;

    const loadData = async () => {
      setIsLoading(true);
      setIsError(false);
      try {
        // GỌI SERVICE Ở ĐÂY
        const data = await reportService.getStudentProgressChart(studentId);
        setApiData(data);
      } catch (error) {
        console.error("Chart load failed:", error);
        setIsError(true); 
        // Khi lỗi, ta vẫn có thể dùng MockData nên không cần setApiData(null)
      } finally {
        setIsLoading(false);
      }
    };

    loadData();
  }, [studentId]);

  const currentData = useMemo(() => {
    // Ưu tiên apiData, fallback về mockData nếu lỗi hoặc đang tải
    const source = apiData || mockDataSources;
    return source[filter];
  }, [filter, apiData]);

  return (
    <div className="bg-white p-6 rounded-2xl shadow-sm border border-gray-100 w-full relative">
      {/* Loading State */}
      {isLoading && (
        <div className="absolute inset-0 bg-white/60 backdrop-blur-[1px] z-10 flex items-center justify-center rounded-2xl">
          <Loader2 className="animate-spin text-indigo-600" size={32} />
        </div>
      )}

      {/* Header */}
      <div className="flex flex-col sm:flex-row justify-between items-start sm:items-center gap-4 mb-8">
        <div>
          <h3 className="font-bold text-gray-800 text-lg flex items-center gap-2">
            <TrendingUp size={20} className="text-indigo-600" />
            Mức độ tiến bộ
          </h3>
          {isError ? (
            <p className="text-sm text-red-500 flex items-center gap-1">
              <AlertCircle size={14} /> Dữ liệu hiện tại là mô phỏng (Kết nối lỗi)
            </p>
          ) : (
            <p className="text-sm text-gray-500">Thống kê điểm số và tỷ lệ hoàn thành</p>
          )}
        </div>

        {/* Filter Buttons */}
        <div className="flex items-center gap-2 bg-gray-50 p-1 rounded-xl border border-gray-100">
          {(['7days', '1month', '5months'] as FilterType[]).map((f) => (
            <button
              key={f}
              onClick={() => setFilter(f)}
              className={`px-3 py-1.5 text-xs font-medium rounded-lg transition-all ${
                filter === f ? 'bg-white shadow-sm text-indigo-600' : 'text-gray-500 hover:text-gray-700'
              }`}
            >
              {f === '7days' ? '7 Ngày' : f === '1month' ? '1 Tháng' : '5 Tháng'}
            </button>
          ))}
        </div>
      </div>

      {/* Recharts Area */}
      <div className="h-[320px] w-full">
        <ResponsiveContainer width="100%" height="100%">
          <AreaChart data={currentData} margin={{ top: 10, right: 10, left: -20, bottom: 0 }}>
            {/* ... Giữ nguyên phần AreaChart, defs, XAxis, YAxis, Tooltip, Legend như cũ ... */}
            <defs>
              <linearGradient id="colorScore" x1="0" y1="0" x2="0" y2="1">
                <stop offset="5%" stopColor="#4f46e5" stopOpacity={0.15}/>
                <stop offset="95%" stopColor="#4f46e5" stopOpacity={0.01}/>
              </linearGradient>
            </defs>
            <CartesianGrid strokeDasharray="3 3" vertical={false} stroke="#f3f4f6" />
            <XAxis dataKey="name" axisLine={false} tickLine={false} tick={{fill: '#6b7280', fontSize: 11}} dy={15} />
            <YAxis axisLine={false} tickLine={false} tick={{fill: '#9ca3af', fontSize: 11}} domain={[0, 100]} />
            <Tooltip 
              contentStyle={{ borderRadius: '16px', border: 'none' }}
              formatter={(value: number | string | any) => {
                if (value === undefined || value === null) return ["0.00", ""];
                return [Number(value).toFixed(2), ""];
              }}
            />
            <Legend verticalAlign="top" align="right" iconType="circle" wrapperStyle={{paddingBottom: '25px', fontSize: '12px'}} />
            <Area name="Điểm thông thạo" type="monotone" dataKey="score" stroke="#4f46e5" strokeWidth={3} fillOpacity={1} fill="url(#colorScore)" />
            {/* <Area name="% Hoàn thành" type="monotone" dataKey="completion" stroke="#10b981" strokeWidth={2} fillOpacity={0.1} fill="#10b981" strokeDasharray="5 5" /> */}
          </AreaChart>
        </ResponsiveContainer>
      </div>
    </div>
  );
};

export default StudentProgressChart;