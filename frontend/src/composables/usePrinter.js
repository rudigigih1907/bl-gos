import { ref } from 'vue'
import {
    GetPrinters
} from '../../bindings/bl-gos/services/printerservice.js'

export function usePrinter(statusMsg) {
    const printers = ref([])
    const selectedPrinter = ref('')

    async function initPrinters(defaultPrinterName = '') {
        printers.value = (await GetPrinters()) || []
        const epson = printers.value.find(
            p => p.toUpperCase().includes('2190') || p.toUpperCase().includes('EPSON')
        )
        selectedPrinter.value = epson || defaultPrinterName || printers.value[0] || ''
    }

    return {
        printers,
        selectedPrinter,
        initPrinters
    }
}