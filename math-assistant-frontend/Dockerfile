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

# Giữ container chạy một lệnh giả để Docker không báo lỗi exit ngay lập tức 
# hoặc đơn giản là để volume được mount xong.
CMD ["sh", "-c", "cp -rp dist/* /app/dist_shared/"]