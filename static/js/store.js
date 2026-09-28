/* VESTRA — storefront interactions (vanilla JS) */
(function () {
	'use strict';

	var $ = function (sel, ctx) { return (ctx || document).querySelector(sel); };
	var $$ = function (sel, ctx) { return Array.prototype.slice.call((ctx || document).querySelectorAll(sel)); };

	/* ---------- Toast ---------- */
	function showToast(msg, success) {
		var el = success ? $('#toast-success') || $('#toast') : $('#toast');
		if (!el) return;
		el.textContent = msg;
		el.classList.add('show');
		clearTimeout(el._t);
		el._t = setTimeout(function () {
			el.classList.remove('show');
		}, 2800);
	}
	window.showToast = showToast;

	/* ---------- Sticky header ---------- */
	var header = $('#site-header');
	function onScroll() {
		if (!header) return;
		header.classList.toggle('scrolled', window.scrollY > 4);
	}
	window.addEventListener('scroll', onScroll, { passive: true });
	onScroll();

	/* ---------- Active nav link ---------- */
	(function () {
		var path = location.pathname;
		var search = location.search;
		var key = null;
		if (path === '/' || path === '') key = 'home';
		else if (path.indexOf('/loja') === 0) key = search.indexOf('sort=newest') !== -1 ? 'newest' : 'shop';
		else if (path.indexOf('/categorias') === 0) key = 'categories';
		else if (path.indexOf('/sobre') === 0) key = 'about';
		if (!key) return;
		$$('[data-nav]').forEach(function (a) {
			if (a.getAttribute('data-nav') === key) {
				a.classList.add('active');
				a.setAttribute('aria-current', 'page');
			}
		});
	})();

	/* ---------- Sheets (mobile menu / search / filters) ---------- */
	function openSheet(el, btn) {
		if (!el) return;
		el.hidden = false;
		if (btn) btn.setAttribute('aria-expanded', 'true');
		document.body.style.overflow = 'hidden';
		requestAnimationFrame(function () {
			el.classList.add('open');
			el.classList.add('is-open');
		});
	}

	function closeSheet(el, btn) {
		if (!el) return;
		el.classList.remove('open');
		el.classList.remove('is-open');
		if (btn) btn.setAttribute('aria-expanded', 'false');
		document.body.style.overflow = '';
		setTimeout(function () {
			if (!el.classList.contains('open') && !el.classList.contains('is-open')) el.hidden = true;
		}, 360);
	}

	/* ---------- Mobile menu ---------- */
	var menuBtn = $('#menu-toggle');
	var menu = $('#mobile-menu');
	var menuClose = $('#menu-close');

	if (menuBtn && menu) {
		menuBtn.addEventListener('click', function (e) {
			if (e) e.preventDefault();
			openSheet(menu, menuBtn);
			if (menu.querySelector('a')) menu.querySelector('a').focus();
		});
	}
	if (menuClose && menu) {
		menuClose.addEventListener('click', function () { closeSheet(menu, menuBtn); });
	}
	if (menu) {
		menu.addEventListener('click', function (e) {
			if (e.target === menu) closeSheet(menu, menuBtn);
		});
		menu.querySelectorAll('a, button[type="submit"]').forEach(function (a) {
			a.addEventListener('click', function () {
				setTimeout(function () { closeSheet(menu, menuBtn); }, 50);
			});
		});
	}

	/* ---------- Search overlay ---------- */
	var searchToggle = $('#search-toggle');
	var searchOverlay = $('#search-overlay');
	var searchClose = $('#search-close');
	var searchInput = $('#search-input');

	if (searchToggle && searchOverlay) {
		searchToggle.addEventListener('click', function (e) {
			if (e) e.preventDefault();
			openSheet(searchOverlay, searchToggle);
			if (searchInput) {
				setTimeout(function () {
					searchInput.focus();
					if (searchInput.setSelectionRange) {
						searchInput.setSelectionRange(searchInput.value.length, searchInput.value.length);
					}
				}, 60);
			}
		});
	}
	if (searchClose && searchOverlay) {
		searchClose.addEventListener('click', function () { closeSheet(searchOverlay, searchToggle); });
	}
	if (searchOverlay) {
		searchOverlay.addEventListener('click', function (e) {
			if (e.target === searchOverlay) closeSheet(searchOverlay, searchToggle);
		});
		document.addEventListener('keydown', function (e) {
			if (e.key === 'Escape' && (!searchOverlay.hidden || searchOverlay.classList.contains('open'))) {
				closeSheet(searchOverlay, searchToggle);
			}
		});
	}

	/* ---------- Shop filters (mobile) ---------- */
	var filters = $('#filters');
	var filtersToggle = $('#filters-toggle');
	var filtersClose = $('#filters-close');
	var filtersBackdrop = $('#filters-backdrop');

	if (filters && filtersToggle) {
		filtersToggle.addEventListener('click', function () {
			openSheet(filters, null);
			if (filtersBackdrop) filtersBackdrop.classList.add('is-open');
		});
		if (filtersClose) {
			filtersClose.addEventListener('click', function () {
				closeSheet(filters, null);
				if (filtersBackdrop) filtersBackdrop.classList.remove('is-open');
			});
		}
		if (filtersBackdrop) {
			filtersBackdrop.addEventListener('click', function () {
				closeSheet(filters, null);
				filtersBackdrop.classList.remove('is-open');
			});
		}
		document.addEventListener('keydown', function (e) {
			if (e.key === 'Escape' && (filters.classList.contains('open') || filters.classList.contains('is-open'))) {
				closeSheet(filters, null);
				if (filtersBackdrop) filtersBackdrop.classList.remove('is-open');
			}
		});
	}

	/* ---------- Sort select → submit filter form ---------- */
	var sortSelect = $('#sort-select');
	if (sortSelect) {
		sortSelect.addEventListener('change', function () {
			var form = $('#filter-form');
			if (form) form.submit();
			else location.href = '/loja?sort=' + encodeURIComponent(sortSelect.value);
		});
	}

	/* ---------- Product gallery ---------- */
	var galleryMain = $('#gallery-main');
	$$('.pdp-thumb').forEach(function (thumb) {
		thumb.addEventListener('click', function () {
			var src = thumb.getAttribute('data-src');
			if (!src || !galleryMain) return;
			galleryMain.src = src;
			galleryMain.alt = thumb.getAttribute('aria-label') || galleryMain.alt;
			$$('.pdp-thumb').forEach(function (t) { t.classList.remove('active'); });
			thumb.classList.add('active');
		});
	});

	/* ---------- Product options → hidden inputs ---------- */
	var addForm = $('#add-to-cart-form');
	if (addForm) {
		var sizeHidden = addForm.querySelector('input[name="size"]');
		var colorHidden = addForm.querySelector('input[name="color"]');
		var sizeDisplay = $('#selected-size-display');

		$$('input[name="size_radio"]', addForm).forEach(function (r) {
			r.addEventListener('change', function () {
				if (sizeHidden) sizeHidden.value = r.value;
				if (sizeDisplay) sizeDisplay.textContent = 'Tamanho Selecionado: ' + r.value;
			});
		});
		$$('input[name="color_radio"]', addForm).forEach(function (r) {
			r.addEventListener('change', function () {
				if (colorHidden) colorHidden.value = r.value;
			});
		});

		// Sync hidden inputs with initial checked radios
		(function () {
			var s = addForm.querySelector('input[name="size_radio"]:checked');
			var co = addForm.querySelector('input[name="color_radio"]:checked');
			if (s && sizeHidden) {
				sizeHidden.value = s.value;
				if (sizeDisplay) sizeDisplay.textContent = 'Tamanho Selecionado: ' + s.value;
			}
			if (co && colorHidden) colorHidden.value = co.value;
		})();
	}

	/* ---------- PDP Accordions ---------- */
	$$('.accordion-trigger').forEach(function (trigger) {
		trigger.addEventListener('click', function () {
			var content = trigger.nextElementSibling;
			var isOpen = trigger.classList.contains('active');
			trigger.classList.toggle('active');
			if (content) {
				content.style.display = isOpen ? 'none' : 'block';
			}
		});
	});

	/* ---------- Quantity steppers ---------- */
	$$('[data-qty]').forEach(function (box) {
		var input = box.querySelector('input[type="number"]');
		var minus = box.querySelector('[data-qty-minus]');
		var plus = box.querySelector('[data-qty-plus]');
		if (!input) return;

		function clamp(v) {
			var max = parseInt(input.getAttribute('max'), 10);
			var min = parseInt(input.getAttribute('min'), 10);
			if (!isNaN(min) && v < min) v = min;
			if (!isNaN(max) && v > max) v = max;
			if (v < 1) v = 1;
			return v;
		}

		if (minus) minus.addEventListener('click', function () {
			var v = clamp(parseInt(input.value, 10) - 1);
			input.value = v;
			input.dispatchEvent(new Event('change', { bubbles: true }));
		});
		if (plus) plus.addEventListener('click', function () {
			var v = clamp(parseInt(input.value, 10) + 1);
			input.value = v;
			input.dispatchEvent(new Event('change', { bubbles: true }));
		});
		input.addEventListener('change', function () {
			input.value = clamp(parseInt(input.value, 10) || 1);
		});
	});

	/* ---------- Cart badge + totals ---------- */
	function setCartBadge(count) {
		var badge = $('[data-cart-count]');
		if (badge) {
			if (count > 0) {
				badge.textContent = count;
				badge.style.display = '';
			} else {
				badge.style.display = 'none';
			}
		}
	}

	function money(v) {
		var n = Math.round(v * 100) / 100;
		var s = n.toLocaleString('pt-PT', { minimumFractionDigits: 2, maximumFractionDigits: 2 });
		return s + ' Kz';
	}

	function refreshSummary(data) {
		var sub = $('[data-summary-subtotal]');
		var ship = $('[data-summary-shipping]');
		var total = $('[data-summary-total]');
		if (sub) sub.textContent = money(data.subtotal);
		if (ship) ship.textContent = data.shipping > 0 ? money(data.shipping) : 'Grátis';
		if (total) total.textContent = money(data.total);
		setCartBadge(data.count);
	}

	function postForm(form, done) {
		var body = new URLSearchParams(new FormData(form));
		fetch(form.action, {
			method: 'POST',
			headers: { 'X-Requested-With': 'XMLHttpRequest' },
			body: body
		}).then(function (r) {
			return r.json().then(function (data) { return { ok: r.ok, data: data }; });
		}).then(function (res) {
			done(null, res);
		}).catch(function (err) {
			done(err, null);
		});
	}

	/* ---------- Add to cart ---------- */
	if (addForm) {
		addForm.addEventListener('submit', function (e) {
			var btn = $('#add-to-cart-btn');
			if (btn && btn.disabled) { e.preventDefault(); return; }

			// Require size when options exist
			var sizeRadios = $$('input[name="size_radio"]', addForm);
			if (sizeRadios.length && !addForm.querySelector('input[name="size_radio"]:checked')) {
				e.preventDefault();
				showToast('Selecione um tamanho.');
				return;
			}

			e.preventDefault();
			btn.disabled = true;

			postForm(addForm, function (err, res) {
				btn.disabled = false;
				if (err || !res.ok) {
					showToast((res && res.data && res.data.error) || 'Não foi possível adicionar. Tente novamente.');
					return;
				}
				var d = res.data;
				setCartBadge(d.count);
				showToast('Adicionado ao carrinho.', true);
				var flash = $('#toast-success');
				if (flash) flash.textContent = 'Produto adicionado ao carrinho.';
			});
		});
	}

	/* ---------- Cart quantity update ---------- */
	function cartUpdate(idx, qty) {
		var body = new URLSearchParams();
		body.append('index', String(idx));
		body.append('qty', String(qty));

		fetch('/carrinho/atualizar', {
			method: 'POST',
			headers: { 'X-Requested-With': 'XMLHttpRequest' },
			body: body
		}).then(function (r) { return r.json(); }).then(function (data) {
			if (!data.ok) return;
			refreshSummary(data);
			var item = document.querySelector('.cart-item[data-line-idx="' + idx + '"]');
			if (item) {
				var q = item.querySelector('[data-cart-qty]');
				if (q) q.value = qty;
				var ls = item.querySelector('[data-line-subtotal]');
				if (ls && data.line_subtotal !== undefined) ls.textContent = money(data.line_subtotal);
			}
			if (data.count === 0) location.reload();
		}).catch(function () { location.reload(); });
	}

	$$('[data-cart-qty]').forEach(function (input) {
		input.addEventListener('change', function () {
			var qty = parseInt(input.value, 10);
			if (isNaN(qty) || qty < 1) qty = 1;
			cartUpdate(input.dataset.idx, qty);
		});
	});
	$$('[data-cart-plus]').forEach(function (btn) {
		btn.addEventListener('click', function () {
			var input = document.querySelector('[data-cart-qty][data-idx="' + btn.dataset.idx + '"]');
			var qty = input ? parseInt(input.value, 10) + 1 : 2;
			cartUpdate(btn.dataset.idx, qty);
		});
	});
	$$('[data-cart-minus]').forEach(function (btn) {
		btn.addEventListener('click', function () {
			var input = document.querySelector('[data-cart-qty][data-idx="' + btn.dataset.idx + '"]');
			var cur = input ? parseInt(input.value, 10) : 1;
			if (cur <= 1) { cartRemove(btn.dataset.idx); return; }
			cartUpdate(btn.dataset.idx, cur - 1);
		});
	});

	/* ---------- Cart remove ---------- */
	function cartRemove(idx) {
		var body = new URLSearchParams();
		body.append('index', String(idx));
		fetch('/carrinho/remover', {
			method: 'POST',
			headers: { 'X-Requested-With': 'XMLHttpRequest' },
			body: body
		}).then(function (r) { return r.json(); }).then(function (data) {
			if (!data.ok) return;
			if (data.count === 0) { location.reload(); return; }
			refreshSummary(data);
			var item = document.querySelector('.cart-item[data-line-idx="' + idx + '"]');
			if (item) item.remove();
			// renumber remaining indexes
			$$('.cart-item').forEach(function (el, i) {
				el.dataset.lineIdx = String(i);
				var inputs = el.querySelectorAll('[data-idx]');
				inputs.forEach(function (inp) { inp.dataset.idx = String(i); });
			});
		}).catch(function () { location.reload(); });
	}

	$$('[data-cart-remove-form]').forEach(function (form) {
		form.addEventListener('submit', function (e) {
			e.preventDefault();
			cartRemove(form.dataset.idx);
		});
	});

	/* ---------- Auto-dismiss flash ---------- */
	$$('.flash, .flash-stack').forEach(function (el) {
		setTimeout(function () {
			el.style.transition = 'opacity 0.4s ease';
			el.style.opacity = '0';
			setTimeout(function () { el.remove(); }, 420);
		}, 5000);
	});
})();