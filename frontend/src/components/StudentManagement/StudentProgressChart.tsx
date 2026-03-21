import React from 'react';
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
import { TrendingUp } from 'lucide-react';

/* =======================
   Types
======================= */
interface ProgressData {
  name: string;      // Tên mốc thời gian (Tháng 1, Tuần 1...)
  score: number;     // Điểm trung bình
  completion: number; // % Hoàn thành bài tập
}

interface Props {
  data?: ProgressData[];
}

/* =======================
   Mock Data (Dữ liệu mẫu)
======================= */
const defaultData: ProgressData[] = [
  { name: 'Tháng 1', score: 45, completion: 30 },
  { name: 'Tháng 2', score: 52, completion: 42 },
  { name: 'Tháng 3', score: 48, completion: 50 },
  { name: 'Tháng 4', score: 65, completion: 68 },
  { name: 'Tháng 5', score: 78, completion: 82 },
  { name: 'Tháng 6', score: 85, completion: 90 },
];

const StudentProgressChart: React.FC<Props> = ({ data = defaultData }) => {
  return (
    <div className="bg-white p-6 rounded-xl shadow-sm border border-gray-100 w-full">
      <div className="flex justify-between items-start mb-6">
        <div>
          <h3 className="font-bold text-gray-800 text-lg flex items-center gap-2">
            <TrendingUp size={20} className="text-indigo-600" />
            Mức độ tiến bộ theo thời gian
          </h3>
          <p className="text-sm text-gray-500">Thống kê điểm số và tỷ lệ hoàn thành bài tập</p>
        </div>
        <select className="text-xs border border-gray-200 rounded-lg px-3 py-1.5 outline-none bg-gray-50 text-gray-600">
          <option>6 tháng gần nhất</option>
          <option>3 tháng gần nhất</option>
        </select>
      </div>

      <div className="h-[300px] w-full">
        <ResponsiveContainer width="100%" height="100%">
          <AreaChart data={data} margin={{ top: 10, right: 10, left: -20, bottom: 0 }}>
            <defs>
              <linearGradient id="colorScore" x1="0" y1="0" x2="0" y2="1">
                <stop offset="5%" stopColor="#4f46e5" stopOpacity={0.1}/>
                <stop offset="95%" stopColor="#4f46e5" stopOpacity={0}/>
              </linearGradient>
            </defs>
            <CartesianGrid strokeDasharray="3 3" vertical={false} stroke="#f0f0f0" />
            <XAxis 
              dataKey="name" 
              axisLine={false} 
              tickLine={false} 
              tick={{fill: '#9ca3af', fontSize: 12}}
              dy={10}
            />
            <YAxis 
              axisLine={false} 
              tickLine={false} 
              tick={{fill: '#9ca3af', fontSize: 12}}
            />
            <Tooltip 
              contentStyle={{ borderRadius: '12px', border: 'none', boxShadow: '0 10px 15px -3px rgba(0,0,0,0.1)' }}
            />
            <Legend verticalAlign="top" align="right" iconType="circle" wrapperStyle={{paddingBottom: '20px', fontSize: '12px'}} />
            
            <Area 
              name="Điểm trung bình"
              type="monotone" 
              dataKey="score" 
              stroke="#4f46e5" 
              strokeWidth={3}
              fillOpacity={1} 
              fill="url(#colorScore)" 
            />
            <Area 
              name="% Hoàn thành"
              type="monotone" 
              dataKey="completion" 
              stroke="#10b981" 
              strokeWidth={2}
              fill="transparent"
              strokeDasharray="5 5"
            />
          </AreaChart>
        </ResponsiveContainer>
      </div>
    </div>
  );
};

export default StudentProgressChart;