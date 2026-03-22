FROM node:20-alpine

WORKDIR /app

COPY package.json package-lock.json ./
RUN npm install

COPY . .

# 使用 Vite 开发服务器，方便调试
EXPOSE 5173

ENV VITE_API_BASE_URL=http://backend:8080

CMD ["npm", "run", "dev", "--", "--host", "0.0.0.0", "--port", "5173"]