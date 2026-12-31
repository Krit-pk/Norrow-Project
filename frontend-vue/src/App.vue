<script setup>
import { ref, onMounted } from 'vue';

const API_URL = 'http://localhost:8080/api';

const currentUser = ref(JSON.parse(localStorage.getItem('currentUser')) || null);
const items = ref([]);
const records = ref([]);
const studentId = ref('');
const password = ref('');
const isRegisterMode = ref(false)
const name = ref('')

async function handleLogin() {
  const res = await fetch(`${API_URL}/login`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ student_id: studentId.value, password: password.value })
  });
  const data = await res.json();
  if (!res.ok) return alert(data.message);

  localStorage.setItem('currentUser', JSON.stringify(data.user));
  currentUser.value = data.user;
  refreshAll();
}

function logout() {
  localStorage.removeItem('currentUser');
  currentUser.value = null;
}

async function loadItems() {
  const res = await fetch(`${API_URL}/items`);
  items.value = await res.json();
}

async function loadRecords() {
  const res = await fetch(`${API_URL}/records`);
  records.value = await res.json();
}

async function borrowItem(itemId) {
  const res = await fetch(`${API_URL}/borrow`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ user_id: currentUser.value.id, item_id: itemId })
  });
  const data = await res.json();
  if (!res.ok) return alert(data.message);
  refreshAll();
}

async function returnItem(recordId) {
  const res = await fetch(`${API_URL}/return/${recordId}`, {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ user_id: currentUser.value.id })
  });
  const data = await res.json();
  if (!res.ok) return alert(data.message);
  refreshAll();
}

function refreshAll() {
  loadItems();
  loadRecords();
}

onMounted(() => {
  if (currentUser.value) {
    refreshAll();
  }
});

// ฟังก์ชันสมัครสมาชิก
const handleRegister = async () => {
  try {
    const res = await fetch(`${API_URL}/register`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        student_id: studentId.value,
        name: name.value,
        password: password.value
      })
    })
    const data = await res.json()
    alert(data.message)

    if (res.ok) {
      // สมัครเสร็จแล้วสลับกลับไปหน้า Login อัตโนมัติ
      isRegisterMode.value = false
      name.value = ''
      password.value = ''
    }
  } catch (err) {
    alert('ไม่สามารถเชื่อมต่อเซิร์ฟเวอร์ได้')
  }
}
</script>

<template>
  <div class="container">
    <!-- หน้า Login/Register -->
    <div v-if="!currentUser" class="login-box">
      <h2>{{ isRegisterMode ? 'สมัครสมาชิก (Vue.js)' : 'เข้าสู่ระบบ (Vue.js)' }}</h2>

      <label>รหัสนักศึกษา</label>
      <input v-model="studentId" type="text" placeholder="เช่น 670001" />

      <!-- แสดงช่องชื่อเฉพาะตอนอยู่ในโหมดสมัครสมาชิก -->
      <div v-if="isRegisterMode">
        <label>ชื่อ-นามสกุล</label>
        <input v-model="name" type="text" placeholder="เช่น somchai" />
      </div>

      <label>รหัสผ่าน</label>
      <input v-model="password" type="password" placeholder="รหัสผ่าน" />

      <button @click="isRegisterMode ? handleRegister() : handleLogin()">
        {{ isRegisterMode ? 'สมัครสมาชิก' : 'เข้าสู่ระบบ' }}
      </button>

      <p style="margin-top: 12px; font-size: 14px;">
        <a href="#" @click.prevent="isRegisterMode = !isRegisterMode">
          {{ isRegisterMode ? 'มีบัญชีอยู่แล้ว? กลับไปเข้าสู่ระบบ' : 'ยังไม่มีบัญชี? สมัครสมาชิกที่นี่' }}
        </a>
      </p>
    </div>

    <!-- หน้าหลัก -->
    <div v-else>
      <header class="header">
        <h2>ระบบยืม-คืนอุปกรณ์</h2>
        <div>
          <span>ผู้ใช้: <b>{{ currentUser.name }}</b></span>
          <button @click="logout" class="btn-logout">ออกจากระบบ</button>
        </div>
      </header>

      <h3>รายการอุปกรณ์</h3>
      <table>
        <thead>
          <tr>
            <th>ชื่ออุปกรณ์</th>
            <th>จำนวนคงเหลือ</th>
            <th>จัดการ</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="item in items" :key="item.id">
            <td>{{ item.name }}</td>
            <td>{{ item.available_qty }} / {{ item.total_qty }}</td>
            <td>
              <button v-if="item.available_qty > 0" @click="borrowItem(item.id)">ยืม</button>
              <span v-else class="text-muted">หมดชั่วคราว</span>
            </td>
          </tr>
        </tbody>
      </table>

      <h3>ประวัติการยืม-คืน</h3>
      <table>
        <thead>
          <tr>
            <th>ผู้ยืม</th>
            <th>อุปกรณ์</th>
            <th>สถานะ</th>
            <th>จัดการ</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="rec in records" :key="rec.id">
            <td>{{ rec.user_name }}</td>
            <td>{{ rec.item_name }}</td>
            <td :class="rec.status === 'borrowed' ? 'status-borrowed' : 'status-returned'">
              {{ rec.status === 'borrowed' ? 'กำลังยืม' : 'คืนแล้ว' }}
            </td>
            <td>
              <template v-if="rec.status === 'borrowed'">
                <button v-if="rec.user_id === currentUser.id" @click="returnItem(rec.id)">
                  คืนของ
                </button>
                <span v-else class="text-muted">รอผู้ยืมคืน</span>
              </template>
              <span v-else>-</span>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>

<style scoped>
.container {
  max-width: 720px;
  margin: 40px auto;
  font-family: sans-serif;
  padding: 0 16px;
}

.card {
  max-width: 360px;
  margin: 0 auto;
  border: 1px solid #444;
  padding: 24px;
  border-radius: 8px;
}

.header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 20px;
  margin-bottom: 20px;
}

.header h2 {
  margin: 0;
}

input {
  display: block;
  width: 100%;
  padding: 8px;
  margin: 6px 0 14px;
  box-sizing: border-box;
}

button {
  padding: 6px 14px;
  cursor: pointer;
}

.btn-logout {
  margin-left: 12px;
}

table {
  width: 100%;
  border-collapse: collapse;
  margin: 10px 0 24px;
}

th,
td {
  border: 1px solid #444;
  padding: 10px;
  text-align: left;
}

.text-muted {
  color: #888;
  font-size: 0.9em;
}

.status-borrowed {
  color: #f59e0b;
}

.status-returned {
  color: #22c55e;
}
</style>