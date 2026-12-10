<script setup>
defineProps({
    activeTab: { type: String, required: true }
})
const emit = defineEmits(['changeTab'])
</script>

<template>
    <nav class="tabs">
        <button type="button" :class="{ active: activeTab === 'form' }" @click="emit('changeTab', 'form')">
            Input 28 Kolom B/L
        </button>
        <button type="button" :class="{ active: activeTab === 'attachment' }" @click="emit('changeTab', 'attachment')">
            Attachment (Desc & Marks)
        </button>
        <button type="button" :class="{ active: activeTab === 'list' }" @click="emit('changeTab', 'list')">
            Daftar B/L Tersimpan
        </button>
    </nav>
</template>