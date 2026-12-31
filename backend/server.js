const express = require("express");
const cors = require("cors");
const mysql = require("mysql2");
const bcrypt = require("bcryptjs");

const app = express();
app.use(cors());
app.use(express.json());

// ตั้งค่าการเชื่อมต่อ MySQL (XAMPP เดิมๆ จะเป็น root และรหัสผ่านว่าง)
const db = mysql.createConnection({
  host: process.env.DB_HOST || "localhost",
  user: process.env.DB_USER || "root",
  password: process.env.DB_PASSWORD || "",
  database: process.env.DB_NAME || "borrow_system",
  allowPublicKeyRetrieval: true,
});

db.connect((err) => {
  if (err) {
    console.error("เชื่อมต่อ Database ไม่สำเร็จ:", err);
    return;
  }
  console.log("เชื่อมต่อ MySQL (borrow_system) สำเร็จแล้ว!");
});

// 1. GET: ดึงรายการของทั้งหมดที่มีให้ยืม
app.get("/api/items", (req, res) => {
  db.query("SELECT * FROM items", (err, results) => {
    if (err) return res.status(500).json(err);
    res.json(results);
  });
});

// 2. GET: ดึงประวัติการยืม-คืนทั้งหมด (ใช้ JOIN เอาชื่อคนกับชื่อของมาโชว์)
app.get("/api/records", (req, res) => {
  const sql = `
        SELECT r.id, r.user_id, u.name AS user_name, i.name AS item_name, 
               r.borrow_date, r.return_date, r.status
        FROM borrow_records r
        JOIN users u ON r.user_id = u.id
        JOIN items i ON r.item_id = i.id
        ORDER BY r.id DESC
    `;
  db.query(sql, (err, results) => {
    if (err) return res.status(500).json(err);
    res.json(results);
  });
});

// 3. POST: ทำรายการ "ยืมของ" (เพิ่มประวัติ + ลดจำนวน available_qty)
app.post("/api/borrow", (req, res) => {
  const { user_id, item_id } = req.body;

  // เช็คก่อนว่าของเหลือให้ยืมไหม
  db.query(
    "SELECT available_qty FROM items WHERE id = ?",
    [item_id],
    (err, results) => {
      if (err) return res.status(500).json(err);
      if (results.length === 0 || results[0].available_qty <= 0) {
        return res
          .status(400)
          .json({ message: "ของชิ้นนี้หมดแล้ว ไม่สามารถยืมได้" });
      }

      // บันทึกลงตาราง borrow_records
      db.query(
        "INSERT INTO borrow_records (user_id, item_id) VALUES (?, ?)",
        [user_id, item_id],
        (err) => {
          if (err) return res.status(500).json(err);

          // ลดจำนวนคงเหลือลง 1
          db.query(
            "UPDATE items SET available_qty = available_qty - 1 WHERE id = ?",
            [item_id],
            (err) => {
              if (err) return res.status(500).json(err);
              res.json({ message: "ยืมของสำเร็จ!" });
            },
          );
        },
      );
    },
  );
});

// 4. PUT: ทำรายการ "คืนของ" (อัปเดตสถานะเป็น returned + เพิ่มจำนวน available_qty กลับ)
app.put("/api/return/:record_id", (req, res) => {
  const { record_id } = req.params;
  const { user_id } = req.body; // รับ user_id ของคนที่กำลังกดคืน

  // ดึง user_id ของคนยืมมาด้วย
  db.query(
    "SELECT user_id, item_id, status FROM borrow_records WHERE id = ?",
    [record_id],
    (err, results) => {
      if (err) return res.status(500).json(err);
      if (results.length === 0)
        return res.status(404).json({ message: "ไม่พบรายการยืมนี้" });

      const record = results[0];

      // เช็คว่าเป็นคนเดียวกับที่ยืมไหม (ใช้ 403 Forbidden = ไม่มีสิทธิ์)
      if (record.user_id !== Number(user_id)) {
        return res
          .status(403)
          .json({
            message: "คุณไม่มีสิทธิ์คืนของรายการนี้ (ต้องให้ผู้ยืมเป็นคนคืน)",
          });
      }

      if (record.status === "returned") {
        return res.status(400).json({ message: "รายการนี้คืนไปแล้ว" });
      }

      // อัปเดตตาราง borrow_records
      db.query(
        "UPDATE borrow_records SET status = 'returned', return_date = NOW() WHERE id = ?",
        [record_id],
        (err) => {
          if (err) return res.status(500).json(err);

          // คืนจำนวนของกลับเข้าสต็อก +1
          db.query(
            "UPDATE items SET available_qty = available_qty + 1 WHERE id = ?",
            [record.item_id],
            (err) => {
              if (err) return res.status(500).json(err);
              res.json({ message: "คืนของสำเร็จ!" });
            },
          );
        },
      );
    },
  );
});

app.listen(3000, () => {
  console.log("Server รันอยู่ที่ http://localhost:3000");
});

// 5. POST: สมัครสมาชิก (ตัวอย่างการเพิ่มข้อมูลเข้า Database)
// API สมัครสมาชิก (Register)
app.post("/api/register", async (req, res) => {
  const { student_id, name, password } = req.body;

  if (!student_id || !name || !password) {
    return res.status(400).json({ message: "กรุณากรอกข้อมูลให้ครบทุกช่อง" });
  }

  try {
    // 1. เข้ารหัสผ่านด้วย bcryptjs
    const hashedPassword = await bcrypt.hash(password, 10);

    // 2. บันทึกลงฐานข้อมูล
    const sql =
      "INSERT INTO users (student_id, name, password) VALUES (?, ?, ?)";
    db.query(sql, [student_id, name, hashedPassword], (err, result) => {
      if (err) {
        if (err.code === "ER_DUP_ENTRY") {
          return res
            .status(400)
            .json({ message: "รหัสนักศึกษานี้มีอยู่ในระบบแล้ว" });
        }
        return res
          .status(500)
          .json({ message: "เกิดข้อผิดพลาดในการบันทึกข้อมูล" });
      }
      res.status(201).json({ message: "สมัครสมาชิกสำเร็จ!" });
    });
  } catch (error) {
    res.status(500).json({ message: "เกิดข้อผิดพลาดที่เซิร์ฟเวอร์" });
  }
});

// 6. POST: เข้าสู่ระบบ (Login)
app.post("/api/login", (req, res) => {
  const { student_id, password } = req.body;

  db.query(
    "SELECT * FROM users WHERE student_id = ?",
    [student_id],
    async (err, results) => {
      if (err) return res.status(500).json(err);
      if (results.length === 0) {
        return res.status(401).json({ message: "ไม่พบรหัสนักศึกษานี้ในระบบ" });
      }

      const user = results[0];
      // เช็ครหัสผ่านที่กรอกมา เทียบกับรหัสที่ถูก Hash ไว้ใน DB
      const isMatch = await bcrypt.compare(password, user.password);
      if (!isMatch) {
        return res.status(401).json({ message: "รหัสผ่านไม่ถูกต้อง" });
      }

      // ส่งข้อมูลผู้ใช้กลับไปให้หน้าเว็บจำไว้ (ห้ามส่ง password กลับไป!)
      res.json({
        message: "เข้าสู่ระบบสำเร็จ",
        user: {
          id: user.id,
          name: user.name,
          student_id: user.student_id,
        },
      });
    },
  );
});
