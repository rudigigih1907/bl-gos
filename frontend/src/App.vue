<script setup>
import { ref, onMounted } from 'vue'
import './assets/bl-app.css'

import { useBL } from './composables/useBL.js'
import TabNavigation from './components/TabNavigation.vue'
import TabFormBL from './components/TabFormBL.vue'

const activeTab = ref('form')
const statusMsg = ref('')
const {
  bl,
  simpanKeMySQL,
} = useBL(statusMsg)

</script>

<template>
  <div class="app-wrapper">
    <!-- HEADER BAR -->
    <header class="header">
      <div>
        <h1>GOS Sistem Cetak B/L (Epson LQ-2190 6 Ply)</h1>
        <small>Ukuran Kertas: 9.5" x 12" (24.13 cm x 30.5 cm) | Area Cetak: 21.6 cm x 30.5 cm (72 Baris x 102
          Kolom)</small>
      </div>
      <div class="actions">
        <button type="button" class="btn btn-save" @click="simpanKeMySQL">Simpan MySQL</button>
      </div>
    </header>

    <div v-if="statusMsg" class="status-banner">{{ statusMsg }}</div>


    <TabFormBL v-if="activeTab === 'form'" :bl="bl" />
  </div>
</template>
