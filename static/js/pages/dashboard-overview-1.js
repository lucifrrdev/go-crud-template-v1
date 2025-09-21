(() => {
  (function () {
    "use strict";

    const t = $("#onboarding-dialog")[0];
    if (!t) return console.error("Modal element not found!");

    const n = tailwind.Modal.getOrCreateInstance(t);

    // Cek localStorage, jika sudah pernah skip, jangan tampilkan modal
    if (localStorage.getItem("seenOnboarding") === "true") {
      console.log("User already seen onboarding. Modal will not show.");
      return;
    }

    // Tampilkan modal setelah 2 detik
    setTimeout(() => {
      n.show();
      console.log("Modal is ready");
    }, 2000);

    // Event delegation untuk tombol Skip Intro
    t.addEventListener("click", function(e) {
      const target = e.target.closest("#skip-onboarding");
      if (target) {
        e.preventDefault();
        console.log("Skip Intro clicked!");
        n.hide(); // tutup modal
        localStorage.setItem("seenOnboarding", "true"); // tandai sudah skip
      }
    });

  })();
})();
