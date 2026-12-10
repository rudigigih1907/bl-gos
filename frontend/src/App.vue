<script setup>
import { ref, onMounted } from 'vue'
import './assets/bl-app.css'

import { useBL } from './composables/useBL.js'
import TabNavigation from './components/TabNavigation.vue'
import TabFormBL from './components/TabFormBL.vue'
import TabSavedList from './components/TabSavedList.vue'
import TabAttachment from './components/TabAttachment.vue'

const activeTab = ref('form')
const statusMsg = ref('')
const {
  bl,
  savedBLs,
  simpanKeMySQL,
  loadSavedBLs,
} = useBL(statusMsg)

async function handleTabChange(tabName) {
  activeTab.value = tabName
  if (tabName === 'form') {
    activeTab.value = tabName
  } else if (tabName === 'list') {
    await loadSavedBLs()
  }
}

async function handleSelectBL(item) {
  bl.value = { ...item }
  activeTab.value = 'form'
  statusMsg.value = '✔ Berhasil memuat B/L ' + item.bl_no + ' dari database MySQL.'
}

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

    <TabNavigation :activeTab="activeTab" @changeTab="handleTabChange" />

    <TabFormBL v-if="activeTab === 'form'" :bl="bl" />
    <TabSavedList v-if="activeTab === 'list'" :savedBLs="savedBLs" @reloadList="loadSavedBLs"
      @selectBL="handleSelectBL" />
    <TabAttachment v-if="activeTab === 'attachment'" :bl="bl" @printAttachment="jenis => cetakAttachment(bl, jenis)" />
  </div>
</template>
