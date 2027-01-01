<script setup lang="ts">
import { ref, computed, onMounted, onBeforeUnmount } from "vue";
import { ElMessage } from "element-plus";
import { Search } from "@element-plus/icons-vue";
import { useRouter, useRoute } from "vue-router";
import {
  getProduct,
  getCustomer,
  addSale,
  getSale,
  addSaleItems,
  getProductUnit,
} from "@/api/services";
import { showError } from "@/composables/useErrorHandler";
import type { Product } from "@/types/product";
import type { Customer } from "@/types/customer";
import type { Currency, PayMethod, SaleDetail } from "@/types/sale";
import AppButton from "../components/AppButton.vue";
import { useAuthStore } from "@/stores/auth.js";
import { currencyLabel } from "@/composables/currency.js";
import { ProductUnitResponse } from "@/types/product_unit";

const router = useRouter();
const route = useRoute();
const auth = useAuthStore();

// same file route as your product page
const FILE_BASE = import.meta.env.VITE_FILE_BASE_URL ?? "/files";
const imageUrl = (rel: string | null) => (rel ? `${FILE_BASE}/${rel}` : "");

/* ---------- append mode (add items to a pending sale) ---------- */
const saleId = route.query.sale_id ? Number(route.query.sale_id) : null;
const isAppend = saleId !== null;
const existing = ref<SaleDetail | null>(null);
type PriceType = "SALE" | "WHOLESALE";

type SaleUnit = ProductUnitResponse & {
  prices?: Partial<Record<PriceType | "COST", number>>;
};

// fetch old order when customer want to add product
const loadExisting = async () => {
  try {
    const res = await getSale(saleId!);
    if (res.data.data.status !== "pending") {
      ElMessage.warning("វិក្កយបត្រនេះមិនអាចបន្ថែមទំនិញបានទេ");
      router.replace("/sales");
      return;
    }
    existing.value = res.data.data;
  } catch (e) {
    showError(e);
    router.replace("/sales");
  }
};

interface CartLine {
  product_id: number;
  unit_id: number;
  price_type: PriceType;
  units: SaleUnit[];
  name: string;
  unit_price: number | null;
  qty: number;
  discount: number;
  currency: string;
}

const cart = ref<CartLine[]>([]);
const customerId = ref<number | null>(null);
const discount = ref(0);
const payments = ref<{ method: PayMethod; amount: number,currency: Currency }[]>([]);
const submitting = ref(false);

/* ---------- products panel (right side) ---------- */
const PRODUCT_PAGE_SIZE = 24;
const products = ref<Product[]>([]);
const productLoading = ref(false);
const productSearch = ref("");
const productPage = ref(1);
const productTotal = ref(0);
const hasMore = computed(() => products.value.length < productTotal.value);

const fetchProducts = async (append = false) => {
  productLoading.value = true;
  try {
    const res = await getProduct({
      page: productPage.value,
      page_size: PRODUCT_PAGE_SIZE,
      name: productSearch.value.trim() || undefined,
    });
    const list = res.data.data ?? [];
    products.value = append ? [...products.value, ...list] : list;
    productTotal.value = res.data.pagination?.totalCount ?? 0;
  } catch (e) {
    showError(e);
  } finally {
    productLoading.value = false;
  }
};

let searchTimer: ReturnType<typeof setTimeout> | undefined;
const onProductSearch = () => {
  clearTimeout(searchTimer);
  searchTimer = setTimeout(() => {
    productPage.value = 1;
    fetchProducts();
  }, 300);
};

const loadMore = () => {
  productPage.value += 1;
  fetchProducts(true);
};

// Enter (e.g. from a barcode scanner) adds the first result
const onSearchEnter = async () => {
  clearTimeout(searchTimer);
  productPage.value = 1;
  await fetchProducts();
  if (products.value.length) {
    addToCart(products.value[0]);
    productSearch.value = "";
    onProductSearch();
  }
};

const priceOf = (units: SaleUnit[], unitId: number, type: PriceType) =>
  units.find((u) => u.unit_id === unitId)?.prices?.[type] ?? null;

const isUsed = (productId: number, unitId: number, except?: CartLine) =>
  cart.value.some(
    (l) => l !== except && l.product_id === productId && l.unit_id === unitId,
  );

const updatePrice = (line: CartLine) => {
  line.unit_price = priceOf(line.units, line.unit_id, line.price_type);
};

const addToCart = async (p: Product) => {
  const findBase = () =>
    cart.value.find(
      (l) => l.product_id === p.id && l.unit_id === p.base_unit_id,
    );

  const line = findBase();
  if (line) {
    line.qty += 1;
    return;
  }

  try {
    const res = await getProductUnit(p.id);
    const units: SaleUnit[] = res.data.data ?? [];
    if (!units.length) return ElMessage.warning("ទំនិញនេះមិនទាន់មានឯកតាទេ");

    // the product may have been added while we were loading
    const added = findBase();
    if (added) {
      added.qty += 1;
      return;
    }

    const free = units.filter((u) => !isUsed(p.id, u.unit_id));
    const unit = free.find((u) => u.unit_id === p.base_unit_id) ?? free[0];
    if (!unit) return ElMessage.warning("ទំនិញនេះមានក្នុងបញ្ជីរួចហើយ");

    cart.value.push({
      product_id: p.id,
      unit_id: unit.unit_id,
      price_type: "SALE",
      units,
      name: p.name,
      unit_price: priceOf(units, unit.unit_id, "SALE"),
      qty: 1,
      discount: 0,
      currency: p.currency_symbol,
    });
  } catch (e) {
    showError(e);
  }
};
const removeLine = (i: number) => cart.value.splice(i, 1);

/* ---------- remote search: customers ---------- */
const customerOptions = ref<Customer[]>([]);
const searchCustomers = async (q: string) => {
  try {
    const res = await getCustomer({
      page: 1,
      page_size: 20,
      name: q.trim() || undefined,
    });
    customerOptions.value = res.data.data ?? [];
  } catch (e) {
    showError(e);
  }
};

/* ---------- totals ---------- */
const lineTotal = (l: CartLine) =>
  Math.max(l.qty * (l.unit_price ?? 0) - l.discount, 0);
const subtotal = computed(() =>
  cart.value.reduce((s, l) => s + lineTotal(l), 0),
);
const grandTotal = computed(() => Math.max(subtotal.value - discount.value, 0));
const paidTotal = computed(() =>
  payments.value.reduce((s, p) => s + (p.amount || 0), 0),
);
const due = computed(() => Math.max(grandTotal.value - paidTotal.value, 0));
// const change = computed(() => Math.max(paidTotal.value - grandTotal.value, 0));

const addPaymentRow = () =>
  payments.value.push({ method: "cash", amount: Number(due.value.toFixed(2)),currency:"USD" });
const removePaymentRow = (i: number) => payments.value.splice(i, 1);
const payFullCash = () => {
  payments.value = [
    { method: "cash", amount: Number(grandTotal.value.toFixed(2)),currency:"USD"  },
  ];
};

/* ---------- submit ---------- */
const submit = async () => {
  if (!cart.value.length) return ElMessage.warning("សូមបន្ថែមទំនិញ");
  if (cart.value.some((l) => !(l.qty > 0)))
    return ElMessage.warning("ចំនួនត្រូវធំជាងសូន្យ");
  if (cart.value.some((l) => l.unit_price == null))
    return ElMessage.warning("ឯកតាខ្លះមិនទាន់មានតម្លៃលក់");
  if (cart.value.some((l) => l.discount > l.qty * l.unit_price!))
    return ElMessage.warning("បញ្ចុះតម្លៃលើសតម្លៃទំនិញ");

  const items = cart.value.map((l) => ({
    product_id: l.product_id,
    unit_id: l.unit_id,
    price_type: l.price_type,
    qty: l.qty,
    discount: l.discount || 0,
  }));

  // append items to an existing pending sale
  if (isAppend) {
    submitting.value = true;
    try {
      await addSaleItems(saleId!, { items });
      ElMessage.success("បានបន្ថែមទំនិញដោយជោគជ័យ");
      router.push("/sales");
    } catch (e) {
      showError(e);
    } finally {
      submitting.value = false;
    }
    return;
  }

  // create a new sale
  if (due.value > 0 && !customerId.value) {
    return ElMessage.warning("ត្រូវជ្រើសរើសអតិថិជន ប្រសិនបើបង់មិនគ្រប់");
  }

  submitting.value = true;
  try {
    const payload = {
      customer_id: customerId.value,
      discount: discount.value,
      items,
      payments: payments.value.filter((p) => p.amount > 0),
    };
    await addSale(payload);
    ElMessage.success("បានលក់ដោយជោគជ័យ");
    router.push("/sales");
  } catch (e) {
    showError(e);
  } finally {
    submitting.value = false;
  }
};

onMounted(() => {
  fetchProducts();
  if (isAppend) {
    loadExisting();
  } else {
    searchCustomers("");
  }
});

onBeforeUnmount(() => clearTimeout(searchTimer));
</script>

<template>
  <div class="panel">
    <div class="panel__title">
      <span>{{ isAppend ? "បន្ថែមទំនិញ" : "លក់ថ្មី" }}</span>
      <app-button
        style="background-color: yellow"
        icon="Back"
        @click="router.push('/sales')"
        >ត្រឡប់ក្រោយ</app-button
      >
    </div>

    <div class="panel__body pos">
      <!-- left: cart + checkout -->
      <div class="pos__left">
        <!-- append mode: show the existing order -->
        <template v-if="isAppend && existing">
          <el-alert
            type="warning"
            :closable="false"
            style="margin-bottom: 12px"
            :title="`បន្ថែមទំនិញទៅ ${existing.invoice_no} (សរុបបច្ចុប្បន្ន ${existing.total.toFixed(2)}${auth.currencySymbol})`"
          />
          <el-table
            :data="existing.items"
            size="small"
            border
            style="margin-bottom: 12px"
          >
            <el-table-column
              prop="product_name"
              label="ផលិតផល"
              min-width="140"
            />
            <el-table-column
              prop="qty"
              label="ចំនួន"
              width="80"
              align="center"
            />
            <el-table-column label="សរុប" width="100" align="right">
              <template #default="{ row }"
                >{{ row.line_total.toFixed(2) }}
                {{ auth.currencySymbol }}</template
              >
            </el-table-column>
          </el-table>
        </template>

        <el-table
          :data="cart"
          border
          size="small"
          empty-text="ចុចលើផលិតផលនៅខាងស្តាំ ដើម្បីបន្ថែម"
        >
          <el-table-column prop="name" label="ផលិតផល" min-width="160" />
          <el-table-column label="ឯកតា" width="130">
            <template #default="{ row }">
              <el-select
                v-model="row.unit_id"
                size="small"
                @change="updatePrice(row as CartLine)"
              >
                <el-option
                  v-for="u in row.units"
                  :key="u.unit_id"
                  :label="u.unit_name"
                  :value="u.unit_id"
                  :disabled="isUsed(row.product_id, u.unit_id, row as CartLine)"
                />
              </el-select>
            </template>
          </el-table-column>
          <el-table-column label="ប្រភេទតម្លៃ" width="130">
            <template #default="{ row }">
              <el-select
                v-model="row.price_type"
                size="small"
                @change="updatePrice(row as CartLine)"
              >
                <el-option value="SALE" label="លក់រាយ" />
                <el-option value="WHOLESALE" label="លក់ដុំ" />
              </el-select>
            </template>
          </el-table-column>
          <el-table-column label="តម្លៃ" width="120" align="right">
            <template #default="{ row }">
              {{
                row.unit_price == null
                  ? "-"
                  : `${row.unit_price.toFixed(2)} ${currencyLabel(row.currency)}`
              }}
            </template>
          </el-table-column>
          <el-table-column label="ចំនួន" width="150" align="center">
            <template #default="{ row }">
              <el-input-number
                v-model="row.qty"
                :min="0.01"
                :precision="2"
                :step="1"
                size="small"
              />
            </template>
          </el-table-column>
          <el-table-column label="បញ្ចុះ" width="130">
            <template #default="{ row }">
              <el-input-number
                v-model="row.discount"
                :min="0"
                :precision="2"
                size="small"
                :controls="false"
              />
            </template>
          </el-table-column>
          <el-table-column label="សរុប" width="150" align="right">
            <template #default="{ row }"
              >{{ lineTotal(row).toFixed(2) }}
              {{ currencyLabel(row.currency) }}</template
            >
          </el-table-column>
          <el-table-column width="80" align="center">
            <template #default="{ $index }">
              <app-button type="danger" @click="removeLine($index)"
                >លុប</app-button
              >
            </template>
          </el-table-column>
        </el-table>

        <div class="pos__checkout" style="background-color: #f8d7da">
          <!-- customer + discount: only when creating a new sale -->
          <el-form v-if="!isAppend" label-position="top" @submit.prevent>
            <el-form-item label="អតិថិជន">
              <el-select
                v-model="customerId"
                filterable
                remote
                clearable
                :remote-method="searchCustomers"
                placeholder="អតិថិជនទូទៅ"
                style="width: 100%"
              >
                <el-option
                  v-for="c in customerOptions"
                  :key="c.id"
                  :value="c.id"
                  :label="c.name"
                />
              </el-select>
            </el-form-item>

            <el-row :gutter="8">
              <el-col :span="24">
                <el-form-item label="បញ្ចុះតម្លៃ">
                  <el-input-number
                    v-model="discount"
                    :min="0"
                    :precision="2"
                    :controls="false"
                    style="width: 100%"
                  >
                    <template #suffix>
                      {{ currencyLabel(auth.currencySymbol) }}
                    </template>
                  </el-input-number>
                </el-form-item>
              </el-col>
            </el-row>
          </el-form>

          <div class="pos__totals">
            <div>
              <span>{{ isAppend ? "សរុបទំនិញថ្មី" : "សរុបរង" }}</span>
              <b
                >{{ subtotal.toFixed(2) }}
                {{ currencyLabel(auth.currencySymbol) }}</b
              >
            </div>
            <div v-if="!isAppend" class="pos__grand">
              <span>សរុប</span
              ><b
                >{{ grandTotal.toFixed(2) }}
                {{ currencyLabel(auth.currencySymbol) }}</b
              >
            </div>
            <div v-else-if="existing" class="pos__grand">
              <span>សរុបថ្មី (បន្ទាប់ពីបន្ថែម)</span>
              <b
                >{{
                  (existing.subtotal + subtotal - existing.discount).toFixed(2)
                }}
                {{ auth.currencySymbol }}</b
              >
            </div>
          </div>

          <!-- payments: only when creating a new sale -->
          <template v-if="!isAppend">
            <div class="pos__pay-head">
              <b>ការបង់ប្រាក់</b>
              <span>
                <app-button size="small" @click="payFullCash"
                  >បង់ពេញ (សាច់ប្រាក់)</app-button
                >
                <app-button size="small" icon="Plus" @click="addPaymentRow"
                  >បន្ថែម</app-button
                >
              </span>
            </div>

            <div v-for="(p, i) in payments" :key="i" class="pos__pay-row">
              <el-select v-model="p.method" style="width: 120px">
                <el-option value="cash" label="សាច់ប្រាក់" />
                <el-option value="bank" label="ធនាគារ" />
                <el-option value="card" label="កាត" />
              </el-select>
            <el-select v-model="p.currency" style="width: 120px">
                <el-option value="KHR" label="រៀល" />
                <el-option value="USD" label="ដុល្លា" />
              </el-select>
              <el-input-number
                v-model="p.amount"
                :min="0"
                :precision="2"
                :controls="false"
                style="flex: 1"
              />
              <el-button type="danger" size="small" @click="removePaymentRow(i)"
                >លុប</el-button
              >
            </div>

            <div class="pos__totals">
              <div>
                <span>បានបង់</span><b>{{ paidTotal.toFixed(2) }}</b>
              </div>
              <div v-if="due > 0" class="pos__due">
                <span>នៅខ្វះ</span
                ><b
                  >{{ due.toFixed(2) }}
                  {{ currencyLabel(auth.currencySymbol) }}</b
                >
              </div>
              <!-- <div v-else><span>អាប់</span><b>{{ change.toFixed(2) }}</b></div> -->
            </div>
          </template>

          <app-button
            type="primary"
            size="large"
            :loading="submitting"
            style="width: 100%; margin-top: 12px"
            @click="submit"
          >
            {{
              isAppend
                ? "បន្ថែមទៅវិក្កយបត្រ"
                : due > 0
                  ? "រក្សាទុក (ជំពាក់)"
                  : "បញ្ចប់ការលក់"
            }}
          </app-button>
        </div>
      </div>

      <!-- right: products -->
      <div class="pos__right">
        <el-input
          v-model="productSearch"
          :prefix-icon="Search"
          placeholder="ស្វែងរកផលិតផល..."
          clearable
          @input="onProductSearch"
          @clear="onProductSearch"
          @keyup.enter="onSearchEnter"
        />

        <div v-loading="productLoading && !products.length" class="pgrid">
          <div
            v-for="p in products"
            :key="p.id"
            class="pcard"
            @click="addToCart(p)"
          >
            <div class="pcard__img">
              <img
                v-if="p.image"
                :src="imageUrl(p.image)"
                :alt="p.name"
                loading="lazy"
              />
              <span v-else class="pcard__noimg">{{
                p.name.charAt(0).toUpperCase()
              }}</span>
              <el-tag
                v-if="p.stock_qty <= 0"
                type="danger"
                size="small"
                class="pcard__badge"
              >អស់ស្តុក</el-tag>
              <el-tag
                v-else-if="p.stock_qty <= p.min_stock"
                type="warning"
                size="small"
                class="pcard__badge"
              >ជិតអស់</el-tag>
            </div>
            <div class="pcard__name" :title="p.name">{{ p.name }}</div>
            <div class="pcard__meta">
              <span>ស្តុក {{ p.stock_qty }}</span>
            </div>
          </div>
        </div>

        <el-empty
          v-if="!productLoading && !products.length"
          description="រកមិនឃើញផលិតផល"
          :image-size="80"
        />

        <div v-if="hasMore" class="pos__more">
          <app-button :loading="productLoading" @click="loadMore"
            >បង្ហាញបន្ថែម</app-button
          >
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.pos {
  display: grid;
  grid-template-columns: 1fr 420px;
  gap: 16px;
  align-items: start;
}
.pos__left {
  min-width: 0;
}
.pos__checkout {
  border: 1px solid var(--el-border-color);
  border-radius: 8px;
  padding: 16px;
  margin-top: 12px;
}

/* products panel */
.pos__right {
  border: 1px solid var(--el-border-color);
  border-radius: 8px;
  padding: 12px;
  position: sticky;
  top: 0;
  max-height: calc(100vh - 140px);
  overflow-y: auto;
}
.pgrid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(120px, 1fr));
  gap: 10px;
  margin-top: 12px;
  min-height: 60px;
}
.pcard {
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 8px;
  padding: 8px;
  cursor: pointer;
  user-select: none;
  transition:
    border-color 0.15s,
    box-shadow 0.15s,
    transform 0.05s;
}
.pcard:hover {
  border-color: var(--el-color-primary);
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.08);
}
.pcard:active {
  transform: scale(0.97);
}
.pcard__img {
  position: relative;
  width: 100%;
  aspect-ratio: 1 / 1;
  border-radius: 6px;
  overflow: hidden;
  background: var(--el-fill-color-light);
  display: flex;
  align-items: center;
  justify-content: center;
}
.pcard__img img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}
.pcard__noimg {
  font-size: 32px;
  font-weight: 600;
  color: var(--el-text-color-placeholder);
}
.pcard__badge {
  position: absolute;
  top: 4px;
  left: 4px;
}
.pcard__name {
  margin-top: 6px;
  font-size: 13px;
  line-height: 1.3;
  height: 34px;
  overflow: hidden;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
}
.pcard__meta {
  display: flex;
  flex-direction: column;
  font-size: 12px;
  margin-top: 2px;
  color: var(--el-text-color-secondary);
}
.pcard__meta b {
  color: var(--el-color-primary);
  font-size: 13px;
}
.pos__more {
  text-align: center;
  margin-top: 12px;
}

/* totals */
.pos__totals > div {
  display: flex;
  justify-content: space-between;
  padding: 4px 0;
}
.pos__grand {
  font-size: 18px;
}
.pos__due {
  color: var(--el-color-danger);
}
.pos__pay-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin: 12px 0 8px;
}
.pos__pay-row {
  display: flex;
  gap: 8px;
  margin-bottom: 8px;
}

@media (max-width: 960px) {
  .pos {
    grid-template-columns: 1fr;
  }
  .pos__right {
    position: static;
    max-height: none;
  }
}
</style>
