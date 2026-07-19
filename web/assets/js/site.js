const menuButton = document.querySelector('.menu-toggle');
const menu = document.querySelector('#primary-nav');
if (menuButton && menu) {
  menuButton.addEventListener('click', () => {
    const open = menu.classList.toggle('open');
    menuButton.setAttribute('aria-expanded', String(open));
  });
}

const filter = document.querySelector('#directory-filter, #archive-filter');
const grid = document.querySelector('[data-filter-grid]');
if (filter && grid) {
  filter.addEventListener('input', () => {
    const query = filter.value.trim().toLowerCase();
    for (const item of grid.children) {
      item.hidden = query !== '' && !item.textContent.toLowerCase().includes(query);
    }
  });
}
