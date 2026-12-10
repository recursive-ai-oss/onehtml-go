// Package ua holds the user agent style sheet of the HTML Standard, section
// "Rendering", as data. The text is generated; the Go files carry its source
// URL, date and checksum.
package ua

//go:generate go run ./gen -in rendering.html -out ua_gen.go

// Prose holds default rules the HTML Standard's rendering section states in
// prose instead of in a style sheet block: the page margin of the body
// element and the textarea box. They follow the sheet's
// blocks, in the same namespace. The last three rules are what browsers
// compute for the centred elements: center and caption are -webkit-center, a
// value that also centres block children, and th is -internal-center, centred unless its parent aligns text otherwise.
const Prose = `body { margin: 8px; }

textarea { display: inline-block; }

center, caption { text-align: -webkit-center; }
th { text-align: -internal-center; }

/* Sizes, cursors and display browsers give form controls and meters that the
   rendering section leaves to the implementation. */
input:not([type=radio i], [type=checkbox i], [type=range i], [type=image i], [type=hidden i],
[type=color i], [type=file i], [type=reset i], [type=button i], [type=submit i]) {
  padding: 1px 2px;
  border-width: 2px;
  border-style: inset;
  cursor: text;
}

input:is([type=reset i], [type=button i], [type=submit i]), button {
  padding: 1px 6px;
  cursor: default;
}

textarea { font-family: monospace; resize: both; }

label { cursor: default; }

meter, progress { display: inline-block; }

/* A list box with size=0 shows four rows, as with no size attribute (HTML
   Standard, the select element); the typed attr() would give it none. */
select:-onehtml-listbox:-onehtml-zero-size { block-size: calc(max(24px, 1lh) * 4); }

/* The parts of a meter (CSS Forms 1, base appearance). */
meter::slider-track { box-sizing: border-box; block-size: 1em; inline-size: 100%; }
meter::slider-fill { box-sizing: border-box; block-size: 100%; background-color: currentColor; }

/* Find-in-page matches: yellow, and orange for the one the user is on, with
   black text, as browsers paint them (CSS Pseudo-Elements 4 section 3.1). */
::search-text { background-color: #ffff00; color: #000000; }
::search-text:current { background-color: #ff9632; color: #000000; }

/* A control the browser filled in is pale blue with the field's text color; the
   author cannot restyle it away. */
input:autofill, textarea:autofill, select:autofill {
  background-color: #e8f0fe !important;
  background-image: none !important;
  color: fieldtext !important;
}

/* A scroll button is a button (CSS Overflow 5 section 3.4). */
::scroll-button(*) {
  display: inline-block;
  box-sizing: border-box;
  padding: 1px 6px;
  cursor: default;
  text-align: center;
  align-content: center;
  appearance: auto;
  letter-spacing: initial;
  word-spacing: initial;
  line-height: initial;
  text-transform: initial;
  text-indent: initial;
  text-shadow: initial;
}
`

// Forced holds the rules added in forced colors mode (CSS Color Adjust 1
// section 3.1): the highlight of mark uses the Mark system color pair instead
// of colors the mode would replace, and a slider keeps the transparent box it
// has in the light scheme instead of having a scheme-dependent fill forced
// into an opaque Canvas. The two svg rules are the ones CSS Color Adjust 1
// section 3.3 expects: an svg keeps its own colours but takes the text colour
// of the page around it, and foreignObject goes back to being adjusted.
const Forced = `mark { color: MarkText; background-color: Mark; }
input[type=range i] { background-color: transparent !important; }
@namespace svg url(http://www.w3.org/2000/svg);
svg|svg { forced-color-adjust: preserve-parent-color; }
svg|foreignObject { forced-color-adjust: auto; }
`
