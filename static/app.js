const API = '/api/products';
const params = new URLSearchParams(location.search);
const editId = params.get('id');

let colors = [];
let sizes = [];
let existingImageUrl = null;
let newImageFile = null;

async function init() {
    if (editId) {
        document.getElementById('page-title').textContent = 'Sửa sản phẩm';
        document.getElementById('submit-label').textContent = '💾 Cập nhật';
        await loadProduct();
    }
}

async function loadProduct() {
    try {
        const response = await fetch(`${API}/${editId}`);
        const product = await response.json();

        document.getElementById('name').value = product.name || '';
        document.getElementById('description').value = product.description || '';
        document.getElementById('quantity').value = product.quantity ?? 0;
        document.getElementById('price').value = product.price || '';

        if (product.sale_price != null) {
            document.getElementById('sale-price').value = product.sale_price;
            calcDiscount();
        }

        colors = product.options?.colors || [];
        sizes = product.options?.sizes || [];
        renderTags();

        if (product.image_url) {
            existingImageUrl = product.image_url;
            showImagePreview(product.image_url);
        }
    } catch {
        toast('Không tải được sản phẩm', 'error');
    }
}

function calcDiscount() {
    const price = parseFloat(document.getElementById('price').value);
    const sale = parseFloat(document.getElementById('sale-price').value);
    const display = document.getElementById('discount-display');

    if (price > 0 && sale > 0 && sale < price) {
        const pct = ((price - sale) / price * 100).toFixed(1);
        const amount = new Intl.NumberFormat('vi-VN', { style: 'currency', currency: 'VND' }).format(price - sale);
        document.getElementById('disc-pct').textContent = pct;
        document.getElementById('disc-amt').textContent = amount;
        display.classList.remove('hidden');
    } else {
        display.classList.add('hidden');
    }
}

function addTag(type, event) {
    if (event && event.key !== 'Enter') return;
    if (event) event.preventDefault();

    const inputId = type === 'color' ? 'color-input' : 'size-input';
    const value = document.getElementById(inputId).value.trim();
    if (!value) return;

    if (type === 'color') {
        if (!colors.includes(value)) colors.push(value);
    } else {
        if (!sizes.includes(value)) sizes.push(value);
    }

    document.getElementById(inputId).value = '';
    renderTags();
}

function removeTag(type, value) {
    if (type === 'color') {
        colors = colors.filter((color) => color !== value);
    } else {
        sizes = sizes.filter((size) => size !== value);
    }
    renderTags();
}

function renderTags() {
    document.getElementById('colors-display').innerHTML = colors
        .map((color) => `<div class="inline-flex items-center gap-1.5 rounded-full border border-stone-200 bg-stone-100 px-3 py-1 text-xs text-stone-700">${escapeHtml(color)}<button type="button" class="text-stone-400 transition hover:text-red-600" onclick="removeTag('color', ${JSON.stringify(color)})">×</button></div>`)
        .join('');

    document.getElementById('sizes-display').innerHTML = sizes
        .map((size) => `<div class="inline-flex items-center gap-1.5 rounded-full border border-stone-200 bg-stone-100 px-3 py-1 text-xs text-stone-700">${escapeHtml(size)}<button type="button" class="text-stone-400 transition hover:text-red-600" onclick="removeTag('size', ${JSON.stringify(size)})">×</button></div>`)
        .join('');
}

function previewImg(event) {
    const file = event.target.files[0];
    if (!file) return;

    newImageFile = file;
    showImagePreview(URL.createObjectURL(file));
}

function handleDrop(event) {
    event.preventDefault();
    document.getElementById('img-drop').classList.remove('border-emerald-500', 'bg-emerald-50');

    const file = event.dataTransfer.files[0];
    if (!file || !file.type.startsWith('image/')) return;

    newImageFile = file;
    showImagePreview(URL.createObjectURL(file));
}

function showImagePreview(url) {
    document.getElementById('img-placeholder').classList.add('hidden');
    document.getElementById('img-preview-el').src = url;
    document.getElementById('img-preview-wrap').classList.remove('hidden');
}

function removeImg() {
    newImageFile = null;
    existingImageUrl = null;
    document.getElementById('img-input').value = '';
    document.getElementById('img-preview-el').src = '';
    document.getElementById('img-preview-wrap').classList.add('hidden');
    document.getElementById('img-placeholder').classList.remove('hidden');
}

async function uploadImage(productId) {
    if (!newImageFile) return;

    const form = new FormData();
    form.append('image', newImageFile);

    const progress = document.getElementById('upload-progress');
    const bar = document.getElementById('upload-bar');
    progress.classList.remove('hidden');
    bar.style.width = '30%';

    await fetch(`${API}/${productId}/image`, { method: 'POST', body: form });
    bar.style.width = '100%';

    setTimeout(() => {
        progress.classList.add('hidden');
        bar.style.width = '0';
    }, 600);
}

function validate() {
    let ok = true;
    const name = document.getElementById('name').value.trim();
    const price = parseFloat(document.getElementById('price').value);
    const qty = parseInt(document.getElementById('quantity').value, 10);
    const sale = parseFloat(document.getElementById('sale-price').value);

    const setError = (fieldId, show) => {
        document.getElementById(fieldId).classList.toggle('has-error', show);
        const errorMsg = document.querySelector(`#${fieldId} .error-msg`);
        if (errorMsg) {
            errorMsg.classList.toggle('hidden', !show);
        }
        if (show) ok = false;
    };

    setError('field-name', !name);
    setError('field-price', !price || price <= 0);
    setError('field-qty', Number.isNaN(qty) || qty < 0);

    if (!Number.isNaN(sale) && sale > 0 && price > 0 && sale >= price) {
        toast('Giá giảm phải nhỏ hơn giá niêm yết', 'error');
        ok = false;
    }

    return ok;
}

async function submit() {
    if (!validate()) return;

    const button = document.getElementById('submit-btn');
    button.disabled = true;
    document.getElementById('submit-label').textContent = '⏳ Đang lưu...';

    const saleValue = document.getElementById('sale-price').value;
    const body = {
        name: document.getElementById('name').value.trim(),
        description: document.getElementById('description').value.trim(),
        price: parseFloat(document.getElementById('price').value),
        sale_price: saleValue ? parseFloat(saleValue) : null,
        quantity: parseInt(document.getElementById('quantity').value, 10) || 0,
        options: { colors, sizes },
    };

    try {
        let productId = editId;

        if (editId) {
            const response = await fetch(`${API}/${editId}`, {
                method: 'PUT',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify(body),
            });

            if (!response.ok) {
                const error = await response.json();
                throw new Error(error.error || 'Cập nhật thất bại');
            }
        } else {
            const response = await fetch(API, {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify(body),
            });

            if (!response.ok) {
                const error = await response.json();
                throw new Error(error.error || 'Tạo thất bại');
            }

            const product = await response.json();
            productId = product.id;
        }

        if (newImageFile && productId) {
            await uploadImage(productId);
        }

        toast(editId ? 'Đã cập nhật sản phẩm!' : 'Đã thêm sản phẩm!', 'success');
        setTimeout(() => (location.href = 'index.html'), 1000);
    } catch (error) {
        toast(error.message, 'error');
        button.disabled = false;
        document.getElementById('submit-label').textContent = editId ? '💾 Cập nhật' : '💾 Lưu sản phẩm';
    }
}

function toast(message, type) {
    const wrap = document.getElementById('toasts');
    const toastEl = document.createElement('div');
    toastEl.className = `rounded-lg px-4 py-3 text-sm font-medium text-white shadow-lg ${type === 'success' ? 'bg-emerald-600' : 'bg-red-600'}`;
    toastEl.textContent = message;
    wrap.appendChild(toastEl);
    setTimeout(() => toastEl.remove(), 3500);
}

function escapeHtml(value) {
    return value
        .replaceAll('&', '&amp;')
        .replaceAll('<', '&lt;')
        .replaceAll('>', '&gt;')
        .replaceAll('"', '&quot;')
        .replaceAll("'", '&#39;');
}

window.addTag = addTag;
window.removeTag = removeTag;
window.calcDiscount = calcDiscount;
window.previewImg = previewImg;
window.handleDrop = handleDrop;
window.removeImg = removeImg;
window.submit = submit;

init();
