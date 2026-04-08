const API = '/api/products';
let all = [];
let delId = null;

async function loadProducts() {
    const list = document.getElementById('list');
    list.innerHTML = '<div class="flex items-center justify-center py-16 text-sm text-stone-500"><div class="h-8 w-8 animate-spin rounded-full border-4 border-stone-200 border-t-emerald-600"></div><span class="ml-3">Đang tải...</span></div>';

    try {
        const response = await fetch(API);
        const data = await response.json();
        all = data.data || [];
        renderStats(all);
        render(all);
    } catch {
        list.innerHTML = '<div class="rounded-xl border border-stone-200 bg-white px-6 py-16 text-center text-stone-500"><div class="mb-3 text-5xl">⚠️</div><h3 class="mb-2 text-base font-semibold text-stone-900">Không kết nối được server</h3><p class="text-sm">Kiểm tra backend đang chạy</p></div>';
    }
}

function renderStats(products) {
    document.getElementById('s-total').textContent = products.length;
    document.getElementById('s-sale').textContent = products.filter((product) => product.sale_price != null).length;
    document.getElementById('s-low').textContent = products.filter((product) => product.quantity > 0 && product.quantity < 10).length;
}

function filterProducts() {
    const query = document.getElementById('search').value.toLowerCase();
    render(query ? all.filter((product) => product.name.toLowerCase().includes(query)) : all);
}

function render(products) {
    const list = document.getElementById('list');

    if (!products.length) {
        list.innerHTML = '<div class="rounded-xl border border-stone-200 bg-white px-6 py-16 text-center text-stone-500"><div class="mb-3 text-5xl">👗</div><h3 class="mb-2 text-base font-semibold text-stone-900">Chưa có sản phẩm nào</h3><p class="text-sm">Bấm "+ Thêm sản phẩm" để bắt đầu</p></div>';
        return;
    }

    list.innerHTML = '<div class="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-3">' + products.map(renderCard).join('') + '</div>';
}

function renderCard(product) {
    const image = product.image_url
        ? `<div class="aspect-4/3 w-full overflow-hidden bg-stone-100"><img class="h-full w-full object-cover" src="${product.image_url}" alt="${escapeHtml(product.name)}" loading="lazy"></div>`
        : `<div class="aspect-4/3 w-full bg-stone-100 text-stone-400"><div class="flex h-full items-center justify-center text-center text-xs"><div><svg class="mx-auto mb-2 opacity-40" width="40" height="40" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5"><rect x="3" y="3" width="18" height="18" rx="2"></rect><circle cx="8.5" cy="8.5" r="1.5"></circle><path d="m21 15-5-5L5 21"></path></svg><span>Chưa có ảnh</span></div></div></div>`;

    let priceHtml = '';
    if (product.sale_price != null) {
        const discount = product.discount_percent ? Math.round(product.discount_percent) : 0;
        priceHtml = `<div class="mb-3 flex flex-wrap items-center gap-2"><span class="text-base font-bold text-black">${formatCurrency(product.sale_price)}</span><span class="text-sm text-stone-400 line-through">${formatCurrency(product.price)}</span><span class="rounded-full bg-red-100 px-2 py-0.5 text-[11px] font-semibold text-red-700">-${discount}%</span></div>`;
    } else {
        priceHtml = `<div class="mb-3 text-base font-bold text-stone-900">${formatCurrency(product.price)}</div>`;
    }

    const tags = [
        ...(product.options?.colors || []).map((color) => `<span class="rounded-full border border-stone-200 bg-stone-100 px-2 py-0.5 text-[11px] text-stone-500">🎨 ${escapeHtml(color)}</span>`),
        ...(product.options?.sizes || []).map((size) => `<span class="rounded-full border border-stone-200 bg-stone-100 px-2 py-0.5 text-[11px] text-stone-500">${escapeHtml(size)}</span>`),
    ].join('');

    let qtyClass = 'text-emerald-600';
    let qtyText = `${product.quantity} cái`;
    if (product.quantity === 0) {
        qtyClass = 'text-red-600';
        qtyText = 'Hết hàng';
    } else if (product.quantity < 10) {
        qtyClass = 'text-amber-600';
        qtyText = `${product.quantity} - Sắp hết`;
    }

    const safeName = product.name.replace(/'/g, "\\'");

    return `<article class="overflow-hidden rounded-xl border border-stone-200 bg-white shadow-sm transition hover:-translate-y-0.5 hover:shadow-md">
        ${image}
        <div class="p-4">
            <h3 class="mb-1 truncate text-[15px] font-semibold text-stone-900" title="${escapeHtml(product.name)}">${escapeHtml(product.name)}</h3>
            <p class="mb-3 line-clamp-2 min-h-10 text-sm text-stone-500">${product.description ? escapeHtml(product.description) : 'Chưa có mô tả'}</p>
            ${priceHtml}
            ${tags ? `<div class="mb-3 flex flex-wrap gap-1.5">${tags}</div>` : ''}
            <div class="mb-4 flex items-center justify-between text-sm"><span class="text-stone-500">Tồn kho</span><span class="font-medium ${qtyClass}">${qtyText}</span></div>
            <div class="flex gap-2">
                <button class="flex-1 rounded-lg border border-stone-200 bg-stone-100 px-3 py-2 text-sm font-medium text-stone-800 transition hover:bg-stone-200" onclick="location.href='product-form.html?id=${product.id}'">✏️ Sửa</button>
                <button class="rounded-lg border border-red-200 bg-red-50 px-3 py-2 text-sm font-medium text-red-600 transition hover:bg-red-100" onclick="openDialog('${product.id}', '${safeName}')">🗑</button>
            </div>
        </div>
    </article>`;
}

function openDialog(id, name) {
    delId = id;
    document.getElementById('del-msg').textContent = `Bạn chắc chắn muốn xoá "${name}"? Không thể hoàn tác.`;
    document.getElementById('del-overlay').classList.remove('hidden');
    document.getElementById('del-overlay').classList.add('flex');
}

function closeDialog() {
    delId = null;
    document.getElementById('del-overlay').classList.add('hidden');
    document.getElementById('del-overlay').classList.remove('flex');
}

async function confirmDelete() {
    if (!delId) return;

    try {
        const response = await fetch(`${API}/${delId}`, { method: 'DELETE' });
        if (response.ok || response.status === 204) {
            toast('Đã xoá sản phẩm', 'success');
            closeDialog();
            loadProducts();
        } else {
            toast('Xoá thất bại', 'error');
        }
    } catch {
        toast('Lỗi kết nối', 'error');
    }
}

function toast(message, type) {
    const wrap = document.getElementById('toasts');
    const toastEl = document.createElement('div');
    toastEl.className = `rounded-lg px-4 py-3 text-sm font-medium text-white shadow-lg ${type === 'success' ? 'bg-emerald-600' : 'bg-red-600'}`;
    toastEl.textContent = message;
    wrap.appendChild(toastEl);
    setTimeout(() => toastEl.remove(), 3000);
}

function formatCurrency(value) {
    return new Intl.NumberFormat('vi-VN', { style: 'currency', currency: 'VND' }).format(value);
}

function escapeHtml(value) {
    return String(value)
        .replaceAll('&', '&amp;')
        .replaceAll('<', '&lt;')
        .replaceAll('>', '&gt;')
        .replaceAll('"', '&quot;')
        .replaceAll("'", '&#39;');
}

window.loadProducts = loadProducts;
window.filterProducts = filterProducts;
window.closeDialog = closeDialog;
window.confirmDelete = confirmDelete;
window.openDialog = openDialog;

loadProducts();
