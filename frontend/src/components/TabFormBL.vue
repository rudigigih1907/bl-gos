<script setup>
defineProps({
    bl: { type: Object, required: true }
})
</script>

<template>
    <section class="tab-content">
        <div class="grid-3">
            <div class="card">
                <h3>Pihak & Rute Kapal (1 - 9)</h3>
                <label>1. Shipper</label>
                <textarea v-model="bl.shipper" rows="5"></textarea>

                <label>2. Consignee</label>
                <textarea v-model="bl.consignee" rows="5"></textarea>

                <label>3. Notify Party</label>
                <textarea v-model="bl.notify_party" rows="5"></textarea>

                <div class="grid-2">
                    <div>
                        <label>4. Pre-carriage by</label>
                        <input v-model="bl.pre_carriage" />
                    </div>
                    <div>
                        <label>5. Place of receipt</label>
                        <input v-model="bl.place_of_receipt" />
                    </div>
                </div>

                <div class="grid-2">
                    <div>
                        <label>6. Ocean Vessel / Voyage No.</label>
                        <input v-model="bl.ocean_vessel" @input="bl.laden_on_board_by = bl.ocean_vessel" />
                    </div>
                    <div>
                        <label>7. Port of loading</label>
                        <input v-model="bl.port_of_loading" />
                    </div>
                </div>

                <div class="grid-2">
                    <div>
                        <label>8. Port of discharge</label>
                        <input v-model="bl.port_of_discharge" />
                    </div>
                    <div>
                        <label>9. Place of delivery</label>
                        <input v-model="bl.place_of_delivery" />
                    </div>
                </div>
            </div>

            <div class="card">
                <h3>Kargo & Kontainer (10 - 16)</h3>
                <div class="grid-2">
                    <div>
                        <label>B/L No.</label>
                        <input v-model="bl.bl_no" class="highlight-input" />
                    </div>
                    <div>
                        <label>No. Seri Blangko (Kanan Bawah)</label>
                        <input v-model="bl.serial_no" />
                    </div>
                </div>

                <label>10. For arrival info & release of cargo contact</label>
                <textarea v-model="bl.arrival_contact" rows="4"></textarea>

                <label>11. Marks & numbers (Container / Seal No.)</label>
                <textarea v-model="bl.marks_and_numbers" rows="5"></textarea>

                <div class="grid-3">
                    <div>
                        <label>12. No. of Cont/Pkgs</label>
                        <textarea v-model="bl.no_of_pkgs" rows="3"></textarea>
                    </div>
                    <div>
                        <label>14. Gross Weight</label>
                        <input v-model="bl.gross_weight" />
                    </div>
                    <div>
                        <label>15. Measurement</label>
                        <input v-model="bl.measurement" />
                    </div>
                </div>

                <label>13. Description of packages and goods</label>
                <textarea v-model="bl.description_of_goods" rows="5"></textarea>

                <label>16. Total number of Containers/Packages (in words)</label>
                <input v-model="bl.total_containers_words" />
            </div>

            <div class="card">
                <h3>Freight, Issue & Laden on Board (17 - 28)</h3>
                <label>17. Freight and charges</label>
                <textarea v-model="bl.freight_and_charges" rows="2"></textarea>

                <div class="grid-3">
                    <div>
                        <label>18. Revenue tons</label>
                        <input v-model="bl.revenue_tons" />
                    </div>
                    <div>
                        <label>19. Rate</label>
                        <input v-model="bl.rate" />
                    </div>
                    <div>
                        <label>20. Per</label>
                        <input v-model="bl.per_unit" />
                    </div>
                </div>

                <div class="grid-2">
                    <div>
                        <label>21. Prepaid</label>
                        <input v-model="bl.prepaid" />
                    </div>
                    <div>
                        <label>22. Collect</label>
                        <input v-model="bl.collect" />
                    </div>
                </div>

                <div class="grid-3">
                    <div>
                        <label>23. Exchange rate</label>
                        <input v-model="bl.exchange_rate" />
                    </div>
                    <div>
                        <label>24. Prepaid at</label>
                        <input v-model="bl.prepaid_at" />
                    </div>
                    <div>
                        <label>25. Payable at</label>
                        <input v-model="bl.payable_at" />
                    </div>
                </div>

                <div class="grid-2">
                    <div>
                        <label>26a. Place of issue</label>
                        <input v-model="bl.place_of_issue" />
                    </div>
                    <div>
                        <label>26b. Date of issue (Pilih Tanggal)</label>
                        <input type="date" v-model="bl.date_of_issue" />
                    </div>
                </div>

                <div class="grid-2">
                    <div>
                        <label>27. Total prepaid (National Curr.)</label>
                        <input v-model="bl.total_prepaid_national" />
                    </div>
                    <div>
                        <label>28. No. of original B(s)/L</label>
                        <input v-model="bl.no_of_original_bl" />
                    </div>
                </div>

                <hr style="margin: 14px 0; border: 0; border-top: 1px solid #cbd5e1;" />
                <h4>Kolom: LADEN ON BOARD THE VESSEL</h4>
                <div class="grid-2">
                    <div>
                        <label>Laden On Board: Date</label>
                        <input type="date" v-model="bl.laden_on_board_date" />
                    </div>
                    <div>
                        <label>Laden On Board: By</label>
                        <input v-model="bl.laden_on_board_by" />
                    </div>
                </div>
            </div>
        </div>
    </section>
</template>