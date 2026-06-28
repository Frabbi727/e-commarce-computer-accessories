// E-Commerce Computer Accessories Application Logic
document.addEventListener('DOMContentLoaded', () => {
  // Application State
  let products = [];
  let cart = JSON.parse(localStorage.getItem('electrogear_cart')) || [];
  let currentCategory = 'all';
  let searchQuery = '';

  // DOM Elements
  const productsContainer = document.getElementById('products-container');
  const catButtons = document.querySelectorAll('.cat-btn');
  const searchInput = document.getElementById('search-input');
  const cartTrigger = document.getElementById('cart-trigger');
  const cartCount = document.getElementById('cart-count');
  const cartDialog = document.getElementById('cart-dialog');
  const closeCartBtn = document.getElementById('close-cart-btn');
  const cartItemsContainer = document.getElementById('cart-items-container');
  const checkoutForm = document.getElementById('checkout-form');
  const cartSubtotal = document.getElementById('cart-subtotal');
  const cartTotal = document.getElementById('cart-total');
  const quickviewDialog = document.getElementById('quickview-dialog');
  const closeQvBtn = document.getElementById('close-qv-btn');
  const qvBodyContent = document.getElementById('qv-body-content');
  const toastContainer = document.getElementById('toast-container');
  const heroFeaturedBtn = document.getElementById('hero-featured-btn');

  // Initialization
  fetchProducts();
  updateCartBadge();

  // --- Fetching Products ---
  async function fetchProducts() {
    try {
      const response = await fetch('/api/products');
      if (!response.ok) throw new Error('Failed to load products');
      products = await response.json();
      renderProducts();
    } catch (error) {
      console.error('Error fetching products:', error);
      showToast('Could not load products. Please try again later.', 'warning');
      productsContainer.innerHTML = `
        <div class="empty-state">
          <p>⚠️ Failed to load premium accessories.</p>
          <button class="btn btn-secondary" onclick="window.location.reload()">Retry</button>
        </div>
      `;
    }
  }

  // --- Render Products Grid ---
  function renderProducts() {
    let filtered = products;

    // Category Filter
    if (currentCategory !== 'all') {
      filtered = filtered.filter(p => p.category === currentCategory);
    }

    // Search Query Filter
    if (searchQuery) {
      const query = searchQuery.toLowerCase();
      filtered = filtered.filter(p => 
        p.name.toLowerCase().includes(query) || 
        p.description.toLowerCase().includes(query)
      );
    }

    if (filtered.length === 0) {
      productsContainer.innerHTML = `
        <div class="empty-state" style="grid-column: 1/-1; text-align: center; padding: 4rem 0;">
          <p>No gear matches your search criteria.</p>
        </div>
      `;
      return;
    }

    productsContainer.innerHTML = filtered.map(product => `
      <article class="product-card glassmorphism">
        <div class="product-img-container">
          <img src="${product.image}" alt="${product.name}" class="product-img" onerror="this.src='https://placehold.co/300x200/151d30/ffffff?text=${encodeURIComponent(product.name)}'">
        </div>
        <div class="product-meta">
          <span class="product-category">${product.category}</span>
          <span class="product-rating">★ ${product.rating.toFixed(1)}</span>
        </div>
        <h3 class="product-name">${product.name}</h3>
        <p class="product-desc">${product.description}</p>
        <div class="product-footer">
          <span class="product-price">$${product.price.toFixed(2)}</span>
          <div style="display: flex; gap: 0.5rem;">
            <button class="card-btn qv-btn" data-id="${product.id}" aria-label="Quick view details">👁️</button>
            <button class="card-btn card-btn-add add-to-cart-btn" data-id="${product.id}">
              <span>Add to Cart</span>
            </button>
          </div>
        </div>
      </article>
    `).join('');

    // Attach Event Listeners to Card Buttons
    document.querySelectorAll('.add-to-cart-btn').forEach(btn => {
      btn.addEventListener('click', (e) => {
        const id = e.currentTarget.getAttribute('data-id');
        addToCart(id);
      });
    });

    document.querySelectorAll('.qv-btn').forEach(btn => {
      btn.addEventListener('click', (e) => {
        const id = e.currentTarget.getAttribute('data-id');
        openQuickView(id);
      });
    });
  }

  // --- Category Tabs Handling ---
  catButtons.forEach(btn => {
    btn.addEventListener('click', (e) => {
      catButtons.forEach(b => b.classList.remove('active'));
      e.currentTarget.classList.add('active');
      currentCategory = e.currentTarget.getAttribute('data-category');
      renderProducts();
    });
  });

  // Footer Navigation Filter Trigger
  document.querySelectorAll('.footer-links a[data-category]').forEach(link => {
    link.addEventListener('click', (e) => {
      e.preventDefault();
      const cat = e.currentTarget.getAttribute('data-category');
      const targetBtn = Array.from(catButtons).find(b => b.getAttribute('data-category') === cat);
      if (targetBtn) targetBtn.click();
    });
  });

  // --- Search Filtering ---
  searchInput.addEventListener('input', (e) => {
    searchQuery = e.target.value.trim();
    renderProducts();
  });

  // --- Cart Operations ---
  function addToCart(productId) {
    const product = products.find(p => p.id === productId);
    if (!product) return;

    const cartItem = cart.find(item => item.productId === productId);
    
    if (cartItem) {
      if (cartItem.quantity >= product.stock) {
        showToast(`Only ${product.stock} units available in stock.`, 'warning');
        return;
      }
      cartItem.quantity += 1;
    } else {
      cart.push({
        productId: productId,
        quantity: 1
      });
    }

    saveCart();
    updateCartBadge();
    showToast(`Added "${product.name}" to cart.`, 'success');
  }

  function updateCartQty(productId, delta) {
    const product = products.find(p => p.id === productId);
    const cartItem = cart.find(item => item.productId === productId);
    if (!cartItem || !product) return;

    const newQty = cartItem.quantity + delta;

    if (newQty <= 0) {
      removeFromCart(productId);
      return;
    }

    if (newQty > product.stock) {
      showToast(`Only ${product.stock} units available.`, 'warning');
      return;
    }

    cartItem.quantity = newQty;
    saveCart();
    renderCart();
    updateCartBadge();
  }

  function removeFromCart(productId) {
    const product = products.find(p => p.id === productId);
    cart = cart.filter(item => item.productId !== productId);
    saveCart();
    renderCart();
    updateCartBadge();
    if (product) {
      showToast(`Removed "${product.name}" from cart.`, 'info');
    }
  }

  function saveCart() {
    localStorage.setItem('electrogear_cart', JSON.stringify(cart));
  }

  function updateCartBadge() {
    const count = cart.reduce((total, item) => total + item.quantity, 0);
    cartCount.textContent = count;
  }

  // --- Shopping Cart Modal ---
  cartTrigger.addEventListener('click', () => {
    renderCart();
    cartDialog.showModal();
  });

  closeCartBtn.addEventListener('click', () => {
    cartDialog.close();
  });

  // Close dialog on clicking outside (backdrop click)
  cartDialog.addEventListener('click', (e) => {
    const rect = cartDialog.getBoundingClientRect();
    const isInDialog = (rect.top <= e.clientY && e.clientY <= rect.top + rect.height &&
      rect.left <= e.clientX && e.clientX <= rect.left + rect.width);
    if (!isInDialog) {
      cartDialog.close();
    }
  });

  function renderCart() {
    if (cart.length === 0) {
      cartItemsContainer.innerHTML = `
        <p class="empty-cart-msg">Your cart is empty. Add some premium gear to get started!</p>
      `;
      checkoutForm.classList.add('hidden');
      return;
    }

    let subtotal = 0;
    cartItemsContainer.innerHTML = cart.map(item => {
      const product = products.find(p => p.id === item.productId);
      if (!product) return '';

      const lineTotal = product.price * item.quantity;
      subtotal += lineTotal;

      return `
        <div class="cart-item">
          <img src="${product.image}" alt="${product.name}" class="cart-item-img" onerror="this.src='https://placehold.co/100/151d30/ffffff?text=${encodeURIComponent(product.name)}'">
          <div class="cart-item-info">
            <h4>${product.name}</h4>
            <div class="cart-item-price">$${product.price.toFixed(2)}</div>
          </div>
          <div class="cart-item-controls">
            <button class="qty-btn" onclick="window.updateCartQty('${product.id}', -1)" aria-label="Decrease quantity">-</button>
            <span class="qty-val">${item.quantity}</span>
            <button class="qty-btn" onclick="window.updateCartQty('${product.id}', 1)" aria-label="Increase quantity">+</button>
            <button class="remove-item" onclick="window.removeFromCart('${product.id}')" aria-label="Remove item">🗑️</button>
          </div>
        </div>
      `;
    }).join('');

    cartSubtotal.textContent = `$${subtotal.toFixed(2)}`;
    cartTotal.textContent = `$${subtotal.toFixed(2)}`;
    
    // Set exact total on the button
    document.getElementById('pay-btn').textContent = `Pay $${subtotal.toFixed(2)}`;

    checkoutForm.classList.remove('hidden');
  }

  // Bind cart helper functions globally for onclick references in dialog HTML string
  window.updateCartQty = updateCartQty;
  window.removeFromCart = removeFromCart;

  // --- Checkout Submission ---
  checkoutForm.addEventListener('submit', async (e) => {
    e.preventDefault();
    
    const submitBtn = document.getElementById('pay-btn');
    submitBtn.disabled = true;
    submitBtn.textContent = 'Processing...';

    const orderData = {
      items: cart,
      name: document.getElementById('checkout-name').value.trim(),
      email: document.getElementById('checkout-email').value.trim(),
      address: document.getElementById('checkout-address').value.trim()
    };

    try {
      const response = await fetch('/api/orders', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(orderData)
      });

      const result = await response.json();

      if (!response.ok) {
        throw new Error(result.message || 'Order execution failed.');
      }

      // Success
      cart = [];
      saveCart();
      updateCartBadge();
      cartDialog.close();
      checkoutForm.reset();

      // Show success popup via another dialog or clean toast
      showToast(`Order Placed! ID: ${result.orderId}. Thank you!`, 'success');
      
      // Update local product stocks dynamically
      fetchProducts();
    } catch (error) {
      console.error('Checkout error:', error);
      showToast(error.message || 'Checkout failed. Please try again.', 'warning');
    } finally {
      submitBtn.disabled = false;
    }
  });

  // --- Quick View Modal ---
  function openQuickView(productId) {
    const product = products.find(p => p.id === productId);
    if (!product) return;

    const specsHTML = Object.entries(product.specifications).map(([key, val]) => `
      <tr>
        <td class="qv-spec-label">${key}</td>
        <td class="qv-spec-value">${val}</td>
      </tr>
    `).join('');

    qvBodyContent.innerHTML = `
      <div class="qv-img-container">
        <img src="${product.image}" alt="${product.name}" class="qv-img" onerror="this.src='https://placehold.co/300x200/151d30/ffffff?text=${encodeURIComponent(product.name)}'">
      </div>
      <div class="qv-details">
        <span class="product-category">${product.category}</span>
        <h3 style="font-size: 1.5rem; margin-bottom: 0.5rem;">${product.name}</h3>
        <span class="product-rating" style="margin-bottom: 1rem;">★ ${product.rating.toFixed(1)}</span>
        <p style="margin-bottom: 1rem;">${product.description}</p>
        <div class="qv-price" style="margin-bottom: 1rem;">$${product.price.toFixed(2)}</div>
        
        <table class="qv-spec-table">
          <thead>
            <tr>
              <th colspan="2" style="text-align: left; font-size: 0.9rem; padding-bottom: 0.5rem; border-bottom: 1px solid var(--border-glass);">Specifications</th>
            </tr>
          </thead>
          <tbody>
            ${specsHTML}
          </tbody>
        </table>

        <button class="btn btn-primary btn-block" style="margin-top: 1.5rem;" onclick="window.quickAddToCart('${product.id}')">Add To Cart</button>
      </div>
    `;

    // Global helper for quickview add to cart button
    window.quickAddToCart = (id) => {
      addToCart(id);
      quickviewDialog.close();
    };

    quickviewDialog.showModal();
  }

  closeQvBtn.addEventListener('click', () => {
    quickviewDialog.close();
  });

  quickviewDialog.addEventListener('click', (e) => {
    const rect = quickviewDialog.getBoundingClientRect();
    const isInDialog = (rect.top <= e.clientY && e.clientY <= rect.top + rect.height &&
      rect.left <= e.clientX && e.clientX <= rect.left + rect.width);
    if (!isInDialog) {
      quickviewDialog.close();
    }
  });

  // Featured flag action
  heroFeaturedBtn.addEventListener('click', () => {
    openQuickView('3'); // ID 3 is the flagship Zenith monitor
  });

  // --- Toast System ---
  function showToast(message, type = 'info') {
    const toast = document.createElement('div');
    toast.className = `toast ${type}`;
    toast.innerHTML = `
      <span>${type === 'success' ? '✅' : type === 'warning' ? '⚠️' : 'ℹ️'}</span>
      <span>${message}</span>
    `;
    
    toastContainer.appendChild(toast);

    // Auto remove after 3.5s
    setTimeout(() => {
      toast.classList.add('toast-fade-out');
      toast.addEventListener('animationend', () => {
        toast.remove();
      });
    }, 3500);
  }
});
