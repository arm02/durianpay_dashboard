<template>
  <div class="login-page">
    <div class="login-container">
      <div class="login-card card">
        <div class="login-header">
          <h1 class="login-title">Sign in to Dashboard</h1>
          <p class="login-subtitle">Durianpay Internal Payment Monitoring System</p>
        </div>

        <!-- Demo Credentials Info -->
        <div class="demo-credentials">
          <h3>Demo Credentials:</h3>
          <div class="demo-credentials__list">
            <div><strong>CS User:</strong> cs@durianpay.com / password123</div>
            <div><strong>Operation User:</strong> operation@durianpay.com / password123</div>
          </div>
        </div>

        <!-- Login Form -->
        <form @submit.prevent="handleSubmit" class="login-form">
          <div class="form-group">
            <label for="email" class="form-label">Email address</label>
            <div class="input-with-icon">
              <span class="input-icon">📧</span>
              <input id="email" v-model="formData.email" type="email"
                :class="['form-input', errors.email && 'form-input--error']" placeholder="Enter your email" required
                autocomplete="email" />
            </div>
            <div v-if="errors.email" class="form-error">{{ errors.email }}</div>
          </div>

          <div class="form-group">
            <label for="password" class="form-label">Password</label>
            <div class="input-with-icon">
              <span class="input-icon">🔒</span>
              <input id="password" v-model="formData.password" :type="showPassword ? 'text' : 'password'"
                :class="['form-input', errors.password && 'form-input--error']" placeholder="Enter your password"
                required autocomplete="current-password" />
              <button type="button" @click="togglePasswordVisibility" class="password-toggle"
                aria-label="Toggle password visibility">
                {{ showPassword ? '🙈' : '👁️' }}
              </button>
            </div>
            <div v-if="errors.password" class="form-error">{{ errors.password }}</div>
          </div>

          <button type="submit" :disabled="isSubmitting || !isFormValid" class="btn btn--primary login-submit">
            <LoadingSpinner v-if="isSubmitting" size="small" />
            {{ isSubmitting ? 'Signing in...' : 'Sign in' }}
          </button>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed } from 'vue';
import { useRouter } from 'vue-router';
import { useAuthStore } from '@/stores/auth-store';
import LoadingSpinner from '@/components/LoadingSpinner.vue';
import type { AuthRequest } from '@/types';

// Router and Store
const router = useRouter();
const authStore = useAuthStore();

// Reactive State
const formData = reactive<AuthRequest>({
  email: '',
  password: '',
});

const errors = reactive<Partial<AuthRequest>>({});
const showPassword = ref(false);
const isSubmitting = ref(false);

// Computed
const isFormValid = computed(() => {
  return formData.email.includes('@') && formData.password.length >= 6;
});

// Methods
const validateForm = (): boolean => {
  // Clear previous errors
  Object.keys(errors).forEach(key => {
    delete errors[key as keyof AuthRequest];
  });

  // Email validation
  if (!formData.email) {
    errors.email = 'Email is required';
  } else if (!formData.email.includes('@')) {
    errors.email = 'Please enter a valid email address';
  }

  // Password validation
  if (!formData.password) {
    errors.password = 'Password is required';
  } else if (formData.password.length < 6) {
    errors.password = 'Password must be at least 6 characters';
  }

  return Object.keys(errors).length === 0;
};

const handleSubmit = async (): Promise<void> => {
  if (!validateForm()) return;

  try {
    isSubmitting.value = true;
    await authStore.login(formData);
    router.push({ name: 'Dashboard' });
  } catch (error) {
    // Error is handled by the store and notification system
    console.error('Login failed:', error);
  } finally {
    isSubmitting.value = false;
  }
};

const togglePasswordVisibility = (): void => {
  showPassword.value = !showPassword.value;
};
</script>

<style lang="scss" scoped>
.login-page {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: var(--spacing-4);

  .login-container {
    width: 100%;
    max-width: 500px;

    .login-card {
      padding: var(--spacing-8);

      .login-header {
        text-align: center;
        margin-bottom: var(--spacing-8);

        .login-icon {
          width: 60px;
          height: 60px;
          background-color: var(--color-primary);
          border-radius: 50%;
          display: flex;
          align-items: center;
          justify-content: center;
          margin: 0 auto var(--spacing-4);
        }

        .login-title {
          color: var(--color-gray-900);
          margin-bottom: var(--spacing-2);
        }

        .login-subtitle {
          color: var(--color-gray-600);
          font-size: var(--font-size-sm);
          margin: 0;
        }
      }

      .demo-credentials {
        background-color: var(--color-primary-light);
        border: 1px solid var(--color-primary);
        border-radius: var(--radius-md);
        padding: var(--spacing-4);
        margin-bottom: var(--spacing-6);

        h3 {
          color: var(--color-primary);
          font-size: var(--font-size-sm);
          font-weight: 600;
          margin-bottom: var(--spacing-2);
        }

        &__list {
          font-size: var(--font-size-sm);
          color: var(--color-primary);
          line-height: 1.5;
        }
      }

      .login-form {
        .input-with-icon {
          position: relative;
          display: flex;
          align-items: center;

          .input-icon {
            position: absolute;
            left: var(--spacing-3);
            z-index: 1;
            font-size: var(--font-size-lg);
          }

          .form-input {
            padding-left: calc(var(--spacing-8) + var(--spacing-2));
            padding-right: calc(var(--spacing-8) + var(--spacing-2));
          }

          .password-toggle {
            position: absolute;
            right: var(--spacing-3);
            background: none;
            border: none;
            cursor: pointer;
            font-size: var(--font-size-lg);
            padding: var(--spacing-1);
            border-radius: var(--radius-sm);
            transition: background-color var(--transition-fast);

            &:hover {
              background-color: var(--color-gray-100);
            }
          }
        }

        .login-submit {
          width: 100%;
          margin-top: var(--spacing-6);
          padding: var(--spacing-4);
          font-size: var(--font-size-base);
          font-weight: 600;
        }
      }
    }
  }
}

/* Responsive Design */
@media (max-width: 480px) {
  .login-page {
    padding: var(--spacing-2);

    .login-container .login-card {
      padding: var(--spacing-6);
    }
  }
}
</style>