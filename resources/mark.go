package resources

// FrameMark is the 40-unit symbol shared by the window and the DMG.
// Keep just two lines on the page so the folded sheet reads at 28 px.
const FrameMark = `
<path d="M2 14V5h9m18 0h9v9M2 26v9h9m18 0h9v-9" fill="none" stroke="currentColor" stroke-width="3.8" stroke-linecap="round" stroke-linejoin="round"/>
<g transform="rotate(-9 20 20)">
  <path d="M8 11h24v13l-5 5H8Z" fill="#ff6c2c"/>
  <path d="M27 29v-5h5Z" fill="#ffc875"/>
  <path d="M13 17h14M13 22h9" stroke="#fff9e9" stroke-width="2.35" stroke-linecap="round" fill="none"/>
</g>`
