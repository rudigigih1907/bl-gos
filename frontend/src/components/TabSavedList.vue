<script setup>
defineProps({
    savedBLs: { type: Array, required: true }
})
const emit = defineEmits(['reloadList', 'selectBL'])
</script>

<template>
    <section class="tab-content">
        <div class="card">
            <div class="flex-between">
                <h3>Daftar B/L yang Tersimpan di MySQL Server</h3>
                <button type="button" class="btn btn-save" @click="emit('reloadList')">
                    Muat Ulang Data
                </button>
            </div>
            <table class="coord-table">
                <thead>
                    <tr>
                        <th>ID</th>
                        <th>Nomor B/L</th>
                        <th>No. Seri</th>
                        <th>Vessel / Voyage</th>
                        <th>Port of Discharge</th>
                        <th>Tanggal Issue</th>
                        <th>Aksi</th>
                    </tr>
                </thead>
                <tbody>
                    <tr v-for="item in savedBLs" :key="item.id">
                        <td>{{ item.id }}</td>
                        <td><strong>{{ item.bl_no }}</strong></td>
                        <td>{{ item.serial_no }}</td>
                        <td>{{ item.ocean_vessel }}</td>
                        <td>{{ item.port_of_discharge }}</td>
                        <td>{{ item.date_of_issue }}</td>
                        <td>
                            <button type="button" class="btn btn-save" style="padding: 4px 10px; font-size: 11px;"
                                @click="emit('selectBL', item)">
                                Pilih / Edit
                            </button>
                        </td>
                    </tr>
                    <tr v-if="savedBLs.length === 0">
                        <td colspan="7" style="text-align: center; color: #64748b;">
                            Belum ada data B/L yang tersimpan di database.
                        </td>
                    </tr>
                </tbody>
            </table>
        </div>
    </section>
</template>