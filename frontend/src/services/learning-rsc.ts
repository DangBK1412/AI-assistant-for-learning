import type { Lesson } from "../pages/Lessons";
import api from "./api"

export interface UploadDocumentRequest {
    file: File;
    title: string;
    grade_level: number;
    class_id?: number; // optional
}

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
    upload: async (data: UploadDocumentRequest) => {
        const formData = new FormData();

        formData.append("file", data.file);
        formData.append("title", data.title);
        formData.append("grade_level", data.grade_level.toString());

        if (data.class_id) {
            formData.append("class_id", data.class_id.toString());
        }

        const response = await api.post("/learning-resources/files/uploads", formData, {
            headers: {
                // axios auto do this
            },
            // upload process (currently optional)
            onUploadProgress: (progressEvent) => {
                const percentCompleted = Math.round((progressEvent.loaded * 100) / progressEvent.total!);
                console.log(`Upload progress: ${percentCompleted}%`);
            }
        });

        return response.data;
    },

    viewFileList: async (filter: ResourceFilter): Promise<PagingResponse<Lesson>> => {
        const response = await api.get<PagingResponse<Lesson>>("/learning-resources/files", {
            params: filter
        });
        return response.data;
    },

    viewFile: async (fileId: number): Promise<{ url: string; contentType: string }> => {
        const response = await api.get(`/learning-resources/files/${fileId}/views`, {
            responseType: 'blob',
        });

        let contentType = (response.headers['content-type'] || '').split(';')[0].trim().toLowerCase();

        const disposition = response.headers['content-disposition'] || '';
        const fileNameMatch = disposition.match(/filename\*?=['"]?(?:UTF-8'')?([^"';]+)['"]?/i);
        const fileName = fileNameMatch ? decodeURIComponent(fileNameMatch[1]) : '';
        const ext = fileName.split('.').pop()?.toLowerCase();

        if (contentType === 'application/zip' || contentType === 'application/x-zip-compressed') {
            if (ext === 'docx') contentType = 'application/vnd.openxmlformats-officedocument.wordprocessingml.document';
            else if (ext === 'doc') contentType = 'application/msword';
            else if (ext === 'xlsx') contentType = 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet';
        }

        const blob = new Blob([response.data], { type: contentType });
        return {
            url: URL.createObjectURL(blob),
            contentType
        };
    }
}