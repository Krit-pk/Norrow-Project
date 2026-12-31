# ใช้ Node.js เวอร์ชัน 20 แบบขนาดเล็ก (alpine)
FROM node:20-alpine

# สร้างโฟลเดอร์ทำงานข้างใน Container
WORKDIR /app

# ก๊อปปี้ไฟล์รายการไลบรารีแล้วสั่งติดตั้ง
COPY package*.json ./
RUN npm install

# ก๊อปปี้โค้ดที่เหลือทั้งหมดเข้าไปใน Container
COPY . .

# เปิดพอร์ต 3000
EXPOSE 3000

# คำสั่งเริ่มต้นเมื่อ Container ทำงาน
CMD ["node", "server.js"]