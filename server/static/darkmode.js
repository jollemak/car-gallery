// Function to toggle dark mode
function toggleDarkMode() {
    const body = document.body;
    body.classList.toggle('dark-mode');

    // Save preference to localStorage
    const isDark = body.classList.contains('dark-mode');
    localStorage.setItem('darkMode', isDark);
}

// Initialize dark mode on page load
function initDarkMode() {
    const savedMode = localStorage.getItem('darkMode') === 'true';
    const body = document.body;

    if (savedMode) {
        body.classList.add('dark-mode');
    }

    // Add toggle button event listener
    const darkModeToggle = document.getElementById('darkmode-toggle');
    if (darkModeToggle) {
        darkModeToggle.addEventListener('click', toggleDarkMode);
    }
}

// Run when DOM is loaded
document.addEventListener('DOMContentLoaded', initDarkMode);