const toggle = document.querySelector('.nav-toggle');
const navLinks = document.querySelector('.nav-links');
if (toggle && navLinks) {
  toggle.addEventListener('click', function () {
    const isOpen = navLinks.classList.toggle('open');
    toggle.setAttribute('aria-expanded', String(isOpen));
  });
  navLinks.querySelectorAll('a').forEach(function (a) {
    a.addEventListener('click', function () {
      if (window.innerWidth <= 980) {
        navLinks.classList.remove('open');
        toggle.setAttribute('aria-expanded', 'false');
      }
    });
  });
  let resizeTimer;
  window.addEventListener('resize', function () {
    clearTimeout(resizeTimer);
    resizeTimer = setTimeout(function () {
      if (window.innerWidth > 980) {
        navLinks.classList.remove('open');
        toggle.setAttribute('aria-expanded', 'false');
      }
    }, 100);
  });
}

document.querySelectorAll('.faq-question').forEach(function (btn) {
  btn.addEventListener('click', function () {
    const item = btn.closest('.faq-item');
    const wasOpen = item.classList.contains('open');
    const list = item.closest('.faq-list');
    if (list) {
      list.querySelectorAll('.faq-item').forEach(function (i) {
        i.classList.remove('open');
        const b = i.querySelector('.faq-question');
        if (b) b.setAttribute('aria-expanded', 'false');
      });
    }
    if (!wasOpen) {
      item.classList.add('open');
      btn.setAttribute('aria-expanded', 'true');
    }
  });
});

function showFeedback(el, type, message) {
  if (!el) return;
  el.className = 'form-feedback ' + type;
  el.textContent = message;
  el.scrollIntoView({ behavior: 'smooth', block: 'nearest' });
}

const apptForm = document.getElementById('appointmentForm');
if (apptForm) {
  apptForm.addEventListener('submit', async function (e) {
    e.preventDefault();
    const feedback = document.getElementById('appt-feedback');
    if (!apptForm.checkValidity()) {
      apptForm.reportValidity();
      return;
    }

    const submitBtn = apptForm.querySelector('button[type="submit"]');
    const originalText = submitBtn ? submitBtn.textContent : '';
    if (submitBtn) {
      submitBtn.disabled = true;
      submitBtn.textContent = 'Submitting...';
    }
    showFeedback(feedback, 'success', 'Submitting your appointment request...');

    const payload = {
      fullName: (apptForm.querySelector('[name="fullName"]') || {}).value || '',
      phone: (apptForm.querySelector('[name="phone"]') || {}).value || '',
      email: (apptForm.querySelector('[name="email"]') || {}).value || '',
      dob: (apptForm.querySelector('[name="dob"]') || {}).value || '',
      service: (apptForm.querySelector('[name="service"]') || {}).value || '',
      location: (apptForm.querySelector('[name="location"]') || {}).value || '',
      date: (apptForm.querySelector('[name="date"]') || {}).value || '',
      time: (apptForm.querySelector('[name="time"]') || {}).value || '',
      visitType: (apptForm.querySelector('[name="visitType"]') || {}).value || '',
      message: (apptForm.querySelector('[name="message"]') || {}).value || ''
    };

    try {
      const res = await fetch('/api/appointments', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(payload)
      });

      const data = await res.json().catch(function () { return {}; });
      if (!res.ok || !data.ok) {
        throw new Error(data.error || 'Unable to save your appointment request.');
      }

      const firstName = (payload.fullName || 'there').trim().split(/\s+/)[0];
      showFeedback(
        feedback,
        'success',
        'Thank you, ' + firstName + '. Your appointment request has been saved (reference #' + data.id + '). Our front desk will confirm your time within one working day.'
      );
      apptForm.reset();
    } catch (err) {
      // Fallback for when the page is opened directly without the Python server.
      const isFile = window.location.protocol === 'file:';
      const msg = isFile
        ? 'This form saves to SQLite through the local server. Please run "python server.py" in the CHIMG-site folder, then open http://127.0.0.1:8000/appointments.html.'
        : (err && err.message ? err.message : 'Something went wrong. Please try again or call (555) 014-2290.');
      showFeedback(feedback, 'error', msg);
    } finally {
      if (submitBtn) {
        submitBtn.disabled = false;
        submitBtn.textContent = originalText;
      }
    }
  });
}

const contactForm = document.getElementById('contactForm');
if (contactForm) {
  contactForm.addEventListener('submit', function (e) {
    e.preventDefault();
    const feedback = document.getElementById('contact-feedback');
    if (!contactForm.checkValidity()) {
      contactForm.reportValidity();
      return;
    }
    const name = (contactForm.querySelector('[name="fullName"]') || {}).value || 'there';
    showFeedback(feedback, 'success', 'Thank you, ' + name.split(' ')[0] + '. Your message has been sent. Our care team will get back to you within one working day.');
    contactForm.reset();
  });
}

document.querySelectorAll('a[href^="#"]').forEach(function (a) {
  a.addEventListener('click', function (e) {
    const id = a.getAttribute('href');
    if (!id || id === '#') return;
    const target = document.querySelector(id);
    if (target) {
      e.preventDefault();
      target.scrollIntoView({ behavior: 'smooth', block: 'start' });
      history.pushState(null, '', id);
    }
  });
});

const header = document.querySelector('.site-header');
function onScroll() {
  if (!header) return;
  header.style.boxShadow = window.scrollY > 10 ? '0 4px 18px rgba(0,0,0,0.04)' : 'none';
}
window.addEventListener('scroll', onScroll, { passive: true });
onScroll();



