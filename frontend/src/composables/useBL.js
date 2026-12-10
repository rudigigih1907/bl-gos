import { ref } from 'vue'
import {
    SaveBL,
    GetBLList
} from '../../bindings/bl-gos/services/databaseservice.js'

export function createEmptyBL() {
    const today = new Date().toISOString().split('T')[0]
    return {
        id: 0,
        bl_no: '',
        serial_no: '',
        shipper: '',
        consignee: '',
        notify_party: '',
        pre_carriage: '',
        place_of_receipt: '',
        ocean_vessel: '',
        port_of_loading: '',
        port_of_discharge: '',
        place_of_delivery: '',
        arrival_contact: '',
        marks_and_numbers: '',
        no_of_pkgs: '',
        description_of_goods: '',
        gross_weight: '',
        measurement: '',
        total_containers_words: '',
        freight_and_charges: '',
        revenue_tons: '',
        rate: '',
        per_unit: '',
        prepaid: '',
        collect: '',
        exchange_rate: '',
        prepaid_at: '',
        payable_at: '',
        place_of_issue: '',
        date_of_issue: today,
        total_prepaid_national: '',
        no_of_original_bl: '',
        laden_on_board_date: today,
        laden_on_board_by: '',
        attachment_desc: '',
        attachment_marks: ''
    }
}

export function useBL(statusMsg) {
    const bl = ref(createEmptyBL())
    const savedBLs = ref([])

    async function simpanKeMySQL() {
        try {
            const res = await SaveBL(bl.value)
            statusMsg.value = '✔ ' + res
            await loadSavedBLs()
        } catch (e) {
            statusMsg.value = 'Gagal simpan ke MySQL: ' + e
        }
    }

    async function loadSavedBLs() {
        try {
            savedBLs.value = (await GetBLList()) || []
        } catch (_) {
            savedBLs.value = []
        }
    }
    
    return {
        bl,
        savedBLs,
        simpanKeMySQL,
        loadSavedBLs
    }
}