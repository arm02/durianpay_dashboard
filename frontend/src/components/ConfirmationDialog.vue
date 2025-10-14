<template>
    <div v-if="isVisible" class="modal-backdrop" @click.self="cancel">
        <div class="modal-content">
            <h3>{{ title }}</h3>
            <p>{{ message }}</p>
            <div class="modal-actions">
                <button @click="confirm">Confirm</button>
                <button @click="cancel">Cancel</button>
            </div>
        </div>
    </div>
</template>

<script setup>
import { ref, defineProps, defineEmits } from 'vue';

const props = defineProps({
    title: {
        type: String,
        default: 'Confirm Action',
    },
    message: {
        type: String,
        default: 'Are you sure you want to proceed?',
    },
});

const emit = defineEmits(['confirmed', 'cancelled']);

const isVisible = ref(false);

const show = () => {
    isVisible.value = true;
};

const hide = () => {
    isVisible.value = false;
};

const confirm = () => {
    emit('confirmed');
    hide();
};

const cancel = () => {
    emit('cancelled');
    hide();
};

defineExpose({ show, hide });
</script>

<style scoped>
.modal-backdrop {
    position: fixed;
    top: 0;
    left: 0;
    width: 100%;
    height: 100%;
    background-color: rgba(0, 0, 0, 0.5);
    display: flex;
    justify-content: center;
    align-items: center;
    z-index: 999;
}

.modal-content {
    background-color: white;
    padding: 20px;
    border-radius: 8px;
    box-shadow: 0 2px 8px rgba(0, 0, 0, 0.26);
    max-width: 400px;
    width: 90%;
}

.modal-actions {
    margin-top: 15px;
    text-align: right;
}

.modal-actions button {
    margin-left: 10px;
    padding: 8px 15px;
    border: none;
    border-radius: 4px;
    cursor: pointer;
}

.modal-actions button:first-child {
    background-color: #4CAF50;
    color: white;
}

.modal-actions button:last-child {
    background-color: #f44336;
    color: white;
}
</style>