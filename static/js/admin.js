/* VESTRA — admin dashboard interactions (vanilla JS) */
(function () {
	'use strict';

	function $(sel, ctx) { return (ctx || document).querySelector(sel); }
	function $$(sel, ctx) { return Array.prototype.slice.call((ctx || document).querySelectorAll(sel)); }

	/* ---------- Sidebar (mobile drawer) ---------- */
	var toggle = $('#menu-toggle');
	var sidebar = $('#sidebar');
	var overlay = $('#sidebar-overlay');

	function setOpen(open) {
		if (!sidebar) return;
		sidebar.classList.toggle('is-open', open);
		if (overlay) overlay.classList.toggle('is-visible', open);
		if (toggle) toggle.setAttribute('aria-expanded', open ? 'true' : 'false');
		document.body.style.overflow = open ? 'hidden' : '';
	}

	if (toggle && sidebar) {
		toggle.addEventListener('click', function () {
			setOpen(!sidebar.classList.contains('is-open'));
		});
		document.addEventListener('keydown', function (e) {
			if (e.key === 'Escape') setOpen(false);
		});
	}
	if (overlay) {
		overlay.addEventListener('click', function () { setOpen(false); });
	}
	if (sidebar) {
		sidebar.querySelectorAll('a').forEach(function (a) {
			a.addEventListener('click', function () { setOpen(false); });
		});
	}

	/* ---------- Active nav ---------- */
	$$('[data-nav]').forEach(function (link) {
		var nav = link.getAttribute('data-nav');
		if (!nav) return;
		var active = document.body.getAttribute('data-nav');
		if (active && nav === active) link.classList.add('is-active');
	});

	/* ---------- Slug auto-generation ---------- */
	function slugify(s) {
		var map = {
			'á': 'a', 'à': 'a', 'ã': 'a', 'â': 'a', 'ä': 'a',
			'é': 'e', 'è': 'e', 'ê': 'e', 'ë': 'e',
			'í': 'i', 'ì': 'i', 'î': 'i', 'ï': 'i',
			'ó': 'o', 'ò': 'o', 'õ': 'o', 'ô': 'o', 'ö': 'o',
			'ú': 'u', 'ù': 'u', 'û': 'u', 'ü': 'u',
			'ç': 'c', 'ñ': 'n'
		};
		return s.toLowerCase()
			.replace(/[áàãâäéèêëíìîïóòõôöúùûüçñ]/g, function (ch) { return map[ch] || ch; })
			.replace(/[^a-z0-9]+/g, '-')
			.replace(/^-+|-+$/g, '')
			.replace(/-{2,}/g, '-');
	}

	var source = $('[data-slug-source]');
	var target = $('[data-slug-target]');
	var slugTouched = false;
	if (source && target) {
		if (target.value) slugTouched = true;
		target.addEventListener('input', function () { slugTouched = true; });
		source.addEventListener('input', function () {
			if (!slugTouched && source.value.trim() !== '') {
				target.value = slugify(source.value);
			}
		});
	}

	/* ---------- Image rows ---------- */
	var addImage = $('[data-add-image]');
	var imageRows = $('#image-rows');

	function makeImageRow(value) {
		var row = document.createElement('div');
		row.className = 'image-row';
		row.innerHTML = '<input class="form__control" type="url" name="images" value="' +
			(value ? value.replace(/"/g, '&quot;') : '') +
			'" placeholder="https://imagem.com/foto.jpg">' +
			'<button class="btn btn--ghost btn--sm" type="button" data-remove-row title="Remover">Remover</button>';
		return row;
	}

	if (addImage && imageRows) {
		addImage.addEventListener('click', function () {
			imageRows.appendChild(makeImageRow(''));
			$('input[type="url"]', imageRows.lastElementChild).focus();
		});
	}

	/* ---------- Variant rows ---------- */
	var addVariant = $('[data-add-variant]');
	var variantBody = $('#variant-table tbody');

	if (addVariant && variantBody) {
		addVariant.addEventListener('click', function () {
			var tr = document.createElement('tr');
			tr.className = 'variant-row';
			tr.innerHTML =
				'<td><input class="form__control" type="text" name="vsize" value="" placeholder="M"></td>' +
				'<td><input class="form__control" type="text" name="vcolor" value="" placeholder="Preto"></td>' +
				'<td><input class="form__control" type="number" name="vstock" value="0" min="0"></td>' +
				'<td><button class="btn btn--ghost btn--sm" type="button" data-remove-row title="Remover">Remover</button></td>';
			variantBody.appendChild(tr);
			$('input', tr).focus();
		});
	}

	/* ---------- Remove row (delegated) ---------- */
	document.addEventListener('click', function (e) {
		var btn = e.target.closest('[data-remove-row]');
		if (!btn) return;
		var row = btn.closest('tr, .image-row');
		if (!row) return;
		var container = row.parentElement;
		if (container && container.id === 'image-rows' && container.querySelectorAll('.image-row').length <= 1) {
			row.querySelector('input').value = '';
			return;
		}
		if (container && container.id === 'variant-table' && container.querySelectorAll('.variant-row').length <= 1) {
			row.querySelectorAll('input').forEach(function (i) { i.value = ''; });
			return;
		}
		row.remove();
	});

	/* ---------- Delete confirmation ---------- */
	$$('form[data-confirm]').forEach(function (form) {
		form.addEventListener('submit', function (e) {
			if (!window.confirm(form.getAttribute('data-confirm'))) {
				e.preventDefault();
			}
		});
	});

	/* ---------- Auto-dismiss flash ---------- */
	$$('.flash').forEach(function (el) {
		setTimeout(function () {
			el.style.transition = 'opacity 0.4s ease';
			el.style.opacity = '0';
			setTimeout(function () { el.remove(); }, 420);
		}, 5000);
	});

	/* ============================================================
	   Table search + client-side pagination
	   ============================================================ */
	var PER_PAGE = 8;

	function initDataTable(wrapper) {
		var table = $('table', wrapper);
		if (!table) return;
		var tbody = $('tbody', table);
		if (!tbody) return;
		var allRows = Array.prototype.slice.call(tbody.querySelectorAll('tr'));
		if (allRows.length === 0) return;

		var filteredRows = allRows.slice();
		var currentPage = 1;
		var totalPages = 1;

		var toolbar = document.createElement('div');
		toolbar.className = 'table-toolbar';

		var searchWrap = document.createElement('div');
		searchWrap.className = 'table-search';
		searchWrap.innerHTML =
			'<span class="table-search__icon"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="11" cy="11" r="8"/><path d="m21 21-4.3-4.3"/></svg></span>' +
			'<input type="text" placeholder="Pesquisar..." aria-label="Pesquisar">';
		var searchInput = $('input', searchWrap);

		var countEl = document.createElement('span');
		countEl.className = 'table-count';
		countEl.textContent = allRows.length + ' registo(s)';

		toolbar.appendChild(searchWrap);
		toolbar.appendChild(countEl);
		wrapper.insertBefore(toolbar, table);

		var pagWrap = document.createElement('div');
		pagWrap.className = 'pagination';
		wrapper.appendChild(pagWrap);

		function getRowText(row) {
			return row.textContent.toLowerCase();
		}

		function applyFilter() {
			var q = searchInput.value.toLowerCase().trim();
			filteredRows = q
				? allRows.filter(function (r) { return getRowText(r).indexOf(q) !== -1; })
				: allRows.slice();
			currentPage = 1;
			totalPages = Math.max(1, Math.ceil(filteredRows.length / PER_PAGE));
			countEl.textContent = filteredRows.length + ' registo(s)';
			render();
		}

		function render() {
			var start = (currentPage - 1) * PER_PAGE;
			var end = start + PER_PAGE;
			allRows.forEach(function (r) { r.classList.add('is-hidden'); });
			filteredRows.slice(start, end).forEach(function (r) { r.classList.remove('is-hidden'); });
			renderPagination();
		}

		function renderPagination() {
			pagWrap.innerHTML = '';
			if (totalPages <= 1) return;

			var prev = document.createElement('button');
			prev.type = 'button';
			prev.className = 'pagination__btn';
			prev.textContent = '\u2039';
			prev.disabled = currentPage <= 1;
			prev.addEventListener('click', function () { if (currentPage > 1) { currentPage--; render(); } });
			pagWrap.appendChild(prev);

			var range = [];
			for (var i = 1; i <= totalPages; i++) {
				if (i === 1 || i === totalPages || (i >= currentPage - 1 && i <= currentPage + 1)) {
					range.push(i);
				} else if (range[range.length - 1] !== '...') {
					range.push('...');
				}
			}
			range.forEach(function (p) {
				if (p === '...') {
					var dots = document.createElement('span');
					dots.className = 'pagination__info';
					dots.textContent = '...';
					pagWrap.appendChild(dots);
				} else {
					var btn = document.createElement('button');
					btn.type = 'button';
					btn.className = 'pagination__btn' + (p === currentPage ? ' is-active' : '');
					btn.textContent = p;
					btn.addEventListener('click', (function (page) {
						return function () { currentPage = page; render(); };
					})(p));
					pagWrap.appendChild(btn);
				}
			});

			var next = document.createElement('button');
			next.type = 'button';
			next.className = 'pagination__btn';
			next.textContent = '\u203A';
			next.disabled = currentPage >= totalPages;
			next.addEventListener('click', function () { if (currentPage < totalPages) { currentPage++; render(); } });
			pagWrap.appendChild(next);
		}

		searchInput.addEventListener('input', applyFilter);
		applyFilter();
	}

	$$('[data-table]').forEach(initDataTable);

	/* ============================================================
	   Dashboard Chart.js charts
	   ============================================================ */
	function initCharts() {
		if (typeof Chart === 'undefined') return;

		var chartDefaults = {
			responsive: true,
			maintainAspectRatio: false,
			plugins: {
				legend: { display: false }
			}
		};

		/* --- Bar chart: vendas últimos 7 dias --- */
		var barEl = document.getElementById('chart-sales');
		if (barEl) {
			var labels = JSON.parse(barEl.getAttribute('data-labels') || '[]');
			var values = JSON.parse(barEl.getAttribute('data-values') || '[]');
			var counts = JSON.parse(barEl.getAttribute('data-counts') || '[]');

			new Chart(barEl, {
				type: 'bar',
				data: {
					labels: labels,
					datasets: [{
						label: 'Receita',
						data: values,
						backgroundColor: 'rgba(20, 19, 18, 0.82)',
						borderRadius: 6,
						borderSkipped: false,
						barPercentage: 0.6,
						categoryPercentage: 0.7
					}]
				},
				options: Object.assign({}, chartDefaults, {
					plugins: {
						legend: { display: false },
						tooltip: {
							backgroundColor: '#1a1917',
							titleFont: { family: '"Archivo", sans-serif', weight: '700', size: 13 },
							bodyFont: { family: '"Manrope", sans-serif', size: 12 },
							padding: 12,
							cornerRadius: 6,
							callbacks: {
								label: function (ctx) {
									var idx = ctx.dataIndex;
									return ' ' + ctx.formattedValue + ' · ' + counts[idx] + ' pedido(s)';
								}
							}
						}
					},
					scales: {
						x: {
							grid: { display: false },
							ticks: {
								font: { family: '"Archivo", sans-serif', size: 11, weight: '600' },
								color: '#8e8b7f'
							},
							border: { display: false }
						},
						y: {
							beginAtZero: true,
							grid: { color: '#e8e6df', drawBorder: false },
							ticks: {
								font: { family: '"Manrope", sans-serif', size: 11 },
								color: '#8e8b7f',
								maxTicksLimit: 5
							},
							border: { display: false }
						}
					}
				})
			});
		}

		/* --- Doughnut chart: pedidos por estado --- */
		var doughnutEl = document.getElementById('chart-status');
		if (doughnutEl) {
			var sLabels = JSON.parse(doughnutEl.getAttribute('data-labels') || '[]');
			var sValues = JSON.parse(doughnutEl.getAttribute('data-values') || '[]');
			var sColors = JSON.parse(doughnutEl.getAttribute('data-colors') || '[]');

			if (sValues.some(function (v) { return v > 0; })) {
				new Chart(doughnutEl, {
					type: 'doughnut',
					data: {
						labels: sLabels,
						datasets: [{
							data: sValues,
							backgroundColor: sColors,
							borderWidth: 2,
							borderColor: '#ffffff',
							hoverBorderWidth: 0,
							hoverOffset: 6
						}]
					},
					options: Object.assign({}, chartDefaults, {
						cutout: '68%',
						plugins: {
							legend: {
								display: true,
								position: 'bottom',
								labels: {
									font: { family: '"Manrope", sans-serif', size: 12, weight: '600' },
									color: '#5a584f',
									padding: 14,
									usePointStyle: true,
									pointStyleWidth: 10
								}
							},
							tooltip: {
								backgroundColor: '#1a1917',
								titleFont: { family: '"Archivo", sans-serif', weight: '700', size: 13 },
								bodyFont: { family: '"Manrope", sans-serif', size: 12 },
								padding: 12,
								cornerRadius: 6,
								callbacks: {
									label: function (ctx) {
										var total = ctx.dataset.data.reduce(function (a, b) { return a + b; }, 0);
										var pct = total > 0 ? Math.round(ctx.raw / total * 100) : 0;
										return ' ' + ctx.label + ': ' + ctx.raw + ' (' + pct + '%)';
									}
								}
							}
						}
					})
				});
			}
		}
	}

	/* Chart.js loads deferred — wait for it */
	if (typeof Chart !== 'undefined') {
		initCharts();
	} else {
		document.addEventListener('DOMContentLoaded', function () {
		 setTimeout(initCharts, 100);
		});
	}
})();
