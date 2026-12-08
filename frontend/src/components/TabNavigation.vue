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
    </nav>
</template>