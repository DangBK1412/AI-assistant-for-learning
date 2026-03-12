FROM node:22-alpine3.20

RUN apk update && apk upgrade --no-cache

WORKDIR /app

ARG VITE_BACKEND_API_URL
ENV VITE_BACKEND_API_URL=$VITE_BACKEND_API_URL

COPY package*.json ./
RUN npm install

COPY . . 

# Build ra thư mục dist
RUN npm run build

# SỬA LẠI LỆNH CMD:
# 1. rm -rf: Xóa sạch file cũ trong volume chung
# 2. cp: Copy file mới vừa build vào
# 3. tail -f: Giữ container luôn sống để Docker không báo "Exited"
CMD ["sh", "-c", "rm -rf /app/dist_shared/* && cp -rp dist/* /app/dist_shared/ && echo 'Update complete' && tail -f /dev/null"]