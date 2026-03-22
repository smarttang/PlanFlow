<template>
  <div class="login-page">
    <div class="login-page__left">
      <div class="login-page__image" aria-hidden="true"></div>
      <div class="login-page__overlay"></div>
      <div class="login-page__tagline">
        <p class="login-page__tagline-text">从期望到执行再到完成</p>
        <p class="login-page__tagline-sub">期望清单 · 执行任务 · 自动日报</p>
      </div>
    </div>

    <div class="login-page__right">
      <div class="login-panel animate-enter">
        <div class="login-brand">
          <div class="login-brand__logo">
            <span class="login-brand__logo-text">PF</span>
          </div>
          <h1 class="login-brand__title">PlanFlow 工作台</h1>
          <p class="login-brand__subtitle">工作任务管理平台</p>
        </div>

        <form @submit.prevent="onSubmit" class="login-form">
          <div class="field">
            <input
              v-model="username"
              type="text"
              placeholder=" "
              class="field__input"
              autocomplete="username"
              @focus="focusUsername = true"
              @blur="focusUsername = !!username"
            />
            <label class="field__label" :class="{ 'field__label--float': username || focusUsername }">账号或邮箱</label>
          </div>
          <div class="field">
            <input
              v-model="password"
              type="password"
              placeholder=" "
              class="field__input"
              autocomplete="current-password"
              @focus="focusPassword = true"
              @blur="focusPassword = !!password"
            />
            <label class="field__label" :class="{ 'field__label--float': password || focusPassword }">密码</label>
          </div>

          <p v-if="error" class="login-error">{{ error }}</p>

          <div class="login-actions">
            <button type="submit" class="submit-btn" :disabled="loading">
              <span v-if="loading" class="submit-btn__spinner"></span>
              <span v-else>登 录</span>
            </button>
            <p class="login-hint">默认账号: admin / Admin123</p>
          </div>
        </form>
      </div>

      <footer class="login-footer">
        <span>PlanFlow</span>
      </footer>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { login } from '../api/auth'
import { setToken, setUser } from '../utils/auth'

const router = useRouter()
const route = useRoute()
const username = ref('')
const password = ref('')
const focusUsername = ref(false)
const focusPassword = ref(false)
const loading = ref(false)
const error = ref('')

async function onSubmit() {
  error.value = ''
  if (!username.value.trim()) {
    error.value = '请输入账号或邮箱'
    return
  }
  if (!password.value) {
    error.value = '请输入密码'
    return
  }
  loading.value = true
  try {
    const res = await login(username.value, password.value)
    setToken(res.token)
    setUser(res.user)
    const redirect = route.query.redirect || '/'
    router.push(redirect)
  } catch (e) {
    error.value = '账号或密码错误'
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.login-page {
  min-height: 100vh;
  display: flex;
  font-family: var(--font-ui);
}

.login-page__left {
  flex: 1;
  min-width: 0;
  position: relative;
  display: flex;
  align-items: flex-end;
  padding: 48px 40px;
}

.login-page__image {
  position: absolute;
  inset: 0;
  background-color: #0f172a;
  background-image: url("https://images.unsplash.com/photo-1506905925346-21bda4d32df4?w=1920");
  background-size: cover;
  background-position: center;
  background-repeat: no-repeat;
}

.login-page__overlay {
  position: absolute;
  inset: 0;
  background: linear-gradient(135deg, rgba(77, 162, 158, 0.35) 0%, rgba(15, 23, 42, 0.6) 50%, rgba(15, 23, 42, 0.85) 100%);
  pointer-events: none;
}

.login-page__tagline {
  position: relative;
  z-index: 1;
}

.login-page__tagline-text {
  font-size: 22px;
  font-weight: 600;
  color: #fff;
  margin: 0 0 6px;
  letter-spacing: 0.02em;
  text-shadow: 0 2px 12px rgba(0, 0, 0, 0.3);
}

.login-page__tagline-sub {
  font-size: 14px;
  color: rgba(255, 255, 255, 0.85);
  margin: 0;
  letter-spacing: 0.08em;
  text-shadow: 0 1px 8px rgba(0, 0, 0, 0.2);
}

.login-page__right {
  width: 480px;
  flex-shrink: 0;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: flex-start;
  background: #fff;
  padding: 30vh 56px 32px;
  box-shadow: -4px 0 24px rgba(0, 0, 0, 0.06);
}

.login-panel {
  width: 100%;
  max-width: 360px;
}

.login-brand {
  text-align: center;
  margin-bottom: 40px;
}

.login-brand__logo {
  width: 140px;
  height: 75px;
  margin: 0 auto 20px;
  border-radius: 12px;
  overflow: hidden;
}

.login-brand__logo-text {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 100%;
  height: 100%;
  font-size: 28px;
  font-weight: 600;
  color: #4da29e;
  background: linear-gradient(135deg, rgba(77, 162, 158, 0.15), rgba(77, 162, 158, 0.08));
}

.login-brand__title {
  font-size: 24px;
  font-weight: 400;
  color: #202124;
  margin: 0 0 8px;
  letter-spacing: -0.02em;
}

.login-brand__subtitle {
  font-size: 16px;
  color: #5f6368;
  margin: 0;
  font-weight: 400;
}

.login-form {
  display: flex;
  flex-direction: column;
  gap: 0;
}

.field {
  position: relative;
  margin-bottom: 24px;
}

.field__input {
  width: 100%;
  height: 56px;
  padding: 24px 16px 8px;
  border: 1px solid #dadce0;
  border-radius: 8px;
  font-size: 16px;
  color: #202124;
  background: #fff;
  outline: none;
  transition: border-color 0.2s, box-shadow 0.2s;
  box-sizing: border-box;
}

.field__input:hover {
  border-color: #5f6368;
}

.field__input:focus {
  border-color: #4da29e;
  box-shadow: 0 0 0 2px rgba(77, 162, 158, 0.2);
}

.field__input::placeholder {
  color: transparent;
}

.field__label {
  position: absolute;
  left: 16px;
  top: 50%;
  transform: translateY(-50%);
  font-size: 16px;
  color: #5f6368;
  pointer-events: none;
  transition: transform 0.15s, font-size 0.15s, color 0.15s;
}

.field__label--float {
  transform: translateY(-28px) scale(0.75);
  transform-origin: left top;
  color: #4da29e;
}

.login-error {
  font-size: 13px;
  color: #d93025;
  margin: -8px 0 24px;
  padding: 0 4px;
}

.login-actions {
  display: flex;
  flex-direction: column;
  align-items: stretch;
  gap: 24px;
}

.login-hint {
  font-size: 12px;
  color: #5f6368;
  text-align: center;
  margin: 0;
  padding: 8px 0;
}

.submit-btn {
  height: 48px;
  padding: 0 24px;
  background: #4da29e;
  color: #fff;
  border: none;
  border-radius: 8px;
  font-size: 15px;
  font-weight: 500;
  cursor: pointer;
  transition: background 0.2s, box-shadow 0.2s;
  display: flex;
  align-items: center;
  justify-content: center;
}

.submit-btn:hover:not(:disabled) {
  background: #3d8280;
  box-shadow: 0 1px 3px rgba(60, 64, 67, 0.2);
}

.submit-btn:active:not(:disabled) {
  box-shadow: inset 0 2px 4px rgba(0, 0, 0, 0.1);
}

.submit-btn:disabled {
  background: #a8dad8;
  cursor: not-allowed;
}

.submit-btn__spinner {
  width: 20px;
  height: 20px;
  border: 2px solid rgba(255, 255, 255, 0.4);
  border-top-color: #fff;
  border-radius: 50%;
  animation: login-spin 0.7s linear infinite;
}

@keyframes login-spin {
  to { transform: rotate(360deg); }
}

.login-footer {
  margin-top: auto;
  padding-top: 32px;
  font-size: 12px;
  color: #5f6368;
  text-align: center;
}

.animate-enter {
  animation: login-card-enter 0.4s ease-out;
}

@keyframes login-card-enter {
  from {
    opacity: 0;
    transform: translateX(12px);
  }
  to {
    opacity: 1;
    transform: translateX(0);
  }
}

@media (max-width: 900px) {
  .login-page {
    flex-direction: column;
  }

  .login-page__left {
    min-height: 280px;
    padding: 32px 24px;
    align-items: flex-end;
  }

  .login-page__tagline-text {
    font-size: 18px;
  }

  .login-page__tagline-sub {
    font-size: 12px;
  }

  .login-page__right {
    width: 100%;
    padding: 40px 24px 24px;
    box-shadow: none;
  }
}
</style>
