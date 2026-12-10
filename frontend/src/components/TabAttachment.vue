<script setup>
defineProps({
    bl: { type: Object, required: true }
})
const emit = defineEmits(['printAttachment'])
</script>

<template>
    <section class="tab-content">
        <div class="grid-2">
            <div class="card">
                <div class="flex-between">
                    <h3>Attachment Halaman 1: DESC OF GOODS</h3>
                </div>
                <textarea v-model="bl.attachment_desc" rows="24" class="mono-area"></textarea>
            </div>
            <div class="card">
                <div class="flex-between">
                    <h3>Attachment Halaman 2: SHIPPING MARKS</h3>
                </div>
                <textarea v-model="bl.attachment_marks" rows="24" class="mono-area"></textarea>
            </div>
        </div>
    </section>
</template>