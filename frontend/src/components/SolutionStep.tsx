import React from 'react';
import { CheckCircle } from 'lucide-react';

/* =======================
   Types
======================= */

type SolutionStepItem = {
  title: string;
  content: string;
  formula?: string;
};

type SolutionStepProps = {
  steps?: SolutionStepItem[];
};

/* =======================
   Component
======================= */

const SolutionStep: React.FC<SolutionStepProps> = ({ steps }) => {
  if (!steps || steps.length === 0) return null;

  return (
    <div className="mt-3 bg-white p-4 rounded-lg border border-gray-200 shadow-sm">
      <h4 className="font-bold text-indigo-600 mb-3">Lời giải chi tiết:</h4>

      <div className="space-y-4">
        {steps.map((step, index) => (
          <div key={index} className="flex gap-3">
            <div className="flex-shrink-0 mt-1">
              <CheckCircle className="w-5 h-5 text-green-500" />
            </div>

            <div>
              <p className="font-semibold text-gray-800">
                Bước {index + 1}: {step.title}
              </p>

              <p className="text-gray-600 text-sm mt-1">
                {step.content}
              </p>

              {step.formula && (
                <code className="block mt-2 bg-gray-100 p-2 rounded text-xs font-mono">
                  {step.formula}
                </code>
              )}
            </div>
          </div>
        ))}
      </div>
    </div>
  );
};

export default SolutionStep;