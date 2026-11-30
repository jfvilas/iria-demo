// The shop's page: the catalogue, and an order button per product. What the API answers is shown as it is.

const status = document.getElementById('status')

function show(kind, text) {
    status.className = kind
    status.textContent = text
}

async function failure(response) {
    const body = await response.text()
    return `HTTP ${response.status}\n${body}`
}

async function order(productId) {
    const response = await fetch('api/orders', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ productId, quantity: 1 })
    })
    if (response.ok) {
        const { orderId } = await response.json()
        show('ok', `Order ${orderId} placed.`)
        load()
    }
    else show('error', await failure(response))
}

async function load() {
    const response = await fetch('api/products')
    const list = document.getElementById('products')
    if (!response.ok) {
        show('error', await failure(response))
        list.innerHTML = ''
        return
    }
    const products = await response.json()
    list.innerHTML = ''
    for (const p of products) {
        const card = document.createElement('div')
        card.className = 'card'
        card.innerHTML = `<div>${p.name}</div><div class="price">${Number(p.price).toFixed(2)} €</div>`
            + `<div class="stock">${p.stock > 0 ? 'In stock' : 'Out of stock'}${p.discountCode ? ` · code ${p.discountCode}` : ''}</div>`
        const button = document.createElement('button')
        button.textContent = 'Buy'
        button.onclick = () => order(p.id)
        card.appendChild(button)
        list.appendChild(card)
    }
}

load()
setInterval(load, 5000)
