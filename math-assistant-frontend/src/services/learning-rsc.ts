import axios from "axios"
import api from "./api"

export interface UploadDocumentRequest {
    file: File;
    title: string;
    grade_level: number;
    class_id?: number; // Dấu ? vì có thể Admin upload chung không cần class_id
}

// types/learning-resource.ts
export interface ResourceFilter {
    page: number;
    page_size: number;
    grade_level?: number;
    subject?: string;
}

export interface PagingResponse<T> {
    items: T[];
    total: number;
    current_page: number;
    total_pages: number;
}

export const learningResourceService = {
    upload: async (data : UploadDocumentRequest) =>{
        const formData = new FormData();
        
        // Đưa các dữ liệu vào FormData
        formData.append("file", data.file);
        formData.append("title", data.title);
        formData.append("grade_level", data.grade_level.toString());
        
        if (data.class_id) {
            formData.append("class_id", data.class_id.toString());
        }

        const response = await api.post("/learning-resources/files/uploads", formData, {
            headers: {
                // Axios sẽ tự động set 'Content-Type': 'multipart/form-data' 
                // kèm theo boundary khi nhận thấy data là FormData
            },
            // Tùy chọn: Theo dõi tiến trình upload (nếu file nặng)
            onUploadProgress: (progressEvent) => {
                const percentCompleted = Math.round((progressEvent.loaded * 100) / progressEvent.total!);
                console.log(`Upload progress: ${percentCompleted}%`);
            }
        });
        
        return response.data;
    },

    getFiles: async (filter: ResourceFilter) => {
        const response = await api.get<PagingResponse<any>>("/learning-resources/files", {
            params: filter // Axios sẽ tự chuyển thành ?page=1&grade_level=6...
        });
        return response.data;
    }
}