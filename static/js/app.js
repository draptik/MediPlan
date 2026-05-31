// Client-side progressive enhancements for MediPlan. The flash-of-unstyled-
// content theme script stays inline in <head> because it must run before first
// paint; everything that can wait for the DOM lives here.
document.addEventListener('DOMContentLoaded', function () {
    // Dark/light theme toggle.
    var toggle = document.querySelector('.js-theme-toggle');
    if (toggle) {
        toggle.addEventListener('click', function () {
            var isDark = document.documentElement.getAttribute('data-theme') === 'dark';
            var next = isDark ? 'light' : 'dark';
            document.documentElement.setAttribute('data-theme', next);
            localStorage.setItem('theme', next);
        });
    }

    // Mirror a source field's value into any [data-mirror] target as the user
    // types (the add form pre-fills current supply from package size).
    document.querySelectorAll('[data-mirror]').forEach(function (target) {
        var source = document.getElementById(target.dataset.mirror);
        if (!source) {
            return;
        }
        source.addEventListener('input', function () {
            target.value = source.value;
        });
    });
});
