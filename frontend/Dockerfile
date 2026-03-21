# Build
FROM node:22-alpine3.20 AS build-stage
WORKDIR /app
ARG VITE_BACKEND_API_URL
ENV VITE_BACKEND_API_URL=$VITE_BACKEND_API_URL
COPY package*.json ./
RUN npm install
COPY . .
RUN npm run build

# for copy
FROM alpine:3.20
WORKDIR /app
# Copy dist folder from stage build to this stage
COPY --from=build-stage /app/dist ./dist
# delete and copy then exit
CMD ["sh", "-c", "rm -rf /app/dist_shared/* && cp -rp /app/dist/* /app/dist_shared/ && echo 'Frontend build copied successfully'"]