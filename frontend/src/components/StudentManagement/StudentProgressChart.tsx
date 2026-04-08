import React, { useState, useMemo } from 'react';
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
  name: string;
  score: number;
  completion: number;
}

type FilterType = '7days' | '1month' | '5months';

/* =======================
    Mock Data
======================= */
const dataSources: Record<FilterType, ProgressData[]> = {
  '7days': [
    { name: 'T2', score: 60, completion: 40 },
    { name: 'T3', score: 65, completion: 55 },
    { name: 'T4', score: 62, completion: 50 },
    { name: 'T5', score: 70, completion: 75 },
    { name: 'T6', score: 82, completion: 80 },
    { name: 'T7', score: 78, completion: 85 },
    { name: 'CN', score: 90, completion: 95 },
  ],
  '1month': [
    { name: 'Tuần 1', score: 55, completion: 45 },
    { name: 'Tuần 2', score: 68, completion: 60 },
    { name: 'Tuần 3', score: 75, completion: 82 },
    { name: 'Tuần 4', score: 88, completion: 92 },
  ],
  '5months': [
    { name: 'Tháng 11', score: 45, completion: 30 },
    { name: 'Tháng 12', score: 52, completion: 42 },
    { name: 'Tháng 1', score: 65, completion: 68 },
    { name: 'Tháng 2', score: 78, completion: 82 },
    { name: 'Tháng 3', score: 92, completion: 95 },
  ],
};

const StudentProgressChart: React.FC = () => {
  const [filter, setFilter] = useState<FilterType>('5months');

  const currentData = useMemo(() => dataSources[filter], [filter]);

  return (
    <div className="bg-white p-6 rounded-2xl shadow-sm border border-gray-100 w-full">
      {/* Header & Filter */}
      <div className="flex flex-col sm:flex-row justify-between items-start sm:items-center gap-4 mb-8">
        <div>
          <h3 className="font-bold text-gray-800 text-lg flex items-center gap-2">
            <TrendingUp size={20} className="text-indigo-600" />
            Mức độ tiến bộ
          </h3>
          <p className="text-sm text-gray-500">Thống kê điểm số và tỷ lệ hoàn thành</p>
        </div>

        <div className="flex items-center gap-2 bg-gray-50 p-1 rounded-xl border border-gray-100">
          <button
            onClick={() => setFilter('7days')}
            className={`px-3 py-1.5 text-xs font-medium rounded-lg transition-all ${
              filter === '7days' ? 'bg-white shadow-sm text-indigo-600' : 'text-gray-500 hover:text-gray-700'
            }`}
          >
            7 Ngày
          </button>
          <button
            onClick={() => setFilter('1month')}
            className={`px-3 py-1.5 text-xs font-medium rounded-lg transition-all ${
              filter === '1month' ? 'bg-white shadow-sm text-indigo-600' : 'text-gray-500 hover:text-gray-700'
            }`}
          >
            1 Tháng
          </button>
          <button
            onClick={() => setFilter('5months')}
            className={`px-3 py-1.5 text-xs font-medium rounded-lg transition-all ${
              filter === '5months' ? 'bg-white shadow-sm text-indigo-600' : 'text-gray-500 hover:text-gray-700'
            }`}
          >
            5 Tháng
          </button>
        </div>
      </div>

      {/* Chart Area */}
      <div className="h-[320px] w-full">
        <ResponsiveContainer width="100%" height="100%">
          <AreaChart data={currentData} margin={{ top: 10, right: 10, left: -20, bottom: 0 }}>
            <defs>
              <linearGradient id="colorScore" x1="0" y1="0" x2="0" y2="1">
                <stop offset="5%" stopColor="#4f46e5" stopOpacity={0.15}/>
                <stop offset="95%" stopColor="#4f46e5" stopOpacity={0.01}/>
              </linearGradient>
              <linearGradient id="colorComp" x1="0" y1="0" x2="0" y2="1">
                <stop offset="5%" stopColor="#10b981" stopOpacity={0.1}/>
                <stop offset="95%" stopColor="#10b981" stopOpacity={0}/>
              </linearGradient>
            </defs>
            
            <CartesianGrid strokeDasharray="3 3" vertical={false} stroke="#f3f4f6" />
            
            <XAxis 
              dataKey="name" 
              axisLine={false} 
              tickLine={false} 
              tick={{fill: '#6b7280', fontSize: 11}}
              dy={15}
            />
            
            <YAxis 
              axisLine={false} 
              tickLine={false} 
              tick={{fill: '#9ca3af', fontSize: 11}}
              domain={[0, 100]}
            />
            
            <Tooltip 
              cursor={{ stroke: '#e5e7eb', strokeWidth: 2 }}
              contentStyle={{ 
                borderRadius: '16px', 
                border: 'none', 
                boxShadow: '0 20px 25px -5px rgba(0,0,0,0.1), 0 10px 10px -5px rgba(0,0,0,0.04)',
                padding: '12px'
              }}
            />
            
            <Legend 
              verticalAlign="top" 
              align="right" 
              iconType="circle" 
              wrapperStyle={{paddingBottom: '25px', fontSize: '12px', fontWeight: 500}} 
            />
            
            <Area 
              name="Điểm trung bình"
              type="monotone" 
              dataKey="score" 
              stroke="#4f46e5" 
              strokeWidth={3}
              fillOpacity={1} 
              fill="url(#colorScore)" 
              animationDuration={800}
            />
            
            <Area 
              name="% Hoàn thành"
              type="monotone" 
              dataKey="completion" 
              stroke="#10b981" 
              strokeWidth={2}
              fillOpacity={1}
              fill="url(#colorComp)"
              strokeDasharray="5 5"
              animationDuration={1000}
            />
          </AreaChart>
        </ResponsiveContainer>
      </div>
    </div>
  );
};

export default StudentProgressChart;