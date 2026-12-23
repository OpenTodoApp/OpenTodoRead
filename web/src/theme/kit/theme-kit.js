// OpenTodo's theme kit at 8cb086e1945c, copied by scripts/sync-themes.mjs. Do not edit.
// ../OpenTodo/web/src/lib/theme/jsonc.ts
/** The text with comments blanked and trailing commas removed; offsets and lines are kept. */
function stripJsonc(text) {
	let out = "";
	let i = 0;
	const n = text.length;
	while (i < n) {
		const c = text[i];
		if (c === "\"") {
			let j = i + 1;
			while (j < n && text[j] !== "\"") j += text[j] === "\\" ? 2 : 1;
			out += text.slice(i, j + 1);
			i = j + 1;
		} else if (c === "/" && text[i + 1] === "/") while (i < n && text[i] !== "\n") {
			out += " ";
			i++;
		}
		else if (c === "/" && text[i + 1] === "*") {
			const end = text.indexOf("*/", i + 2);
			const stop = end < 0 ? n : end + 2;
			out += text.slice(i, stop).replace(/[^\n]/g, " ");
			i = stop;
		} else {
			out += c;
			i++;
		}
	}
	let result = "";
	let inString = false;
	for (let k = 0; k < out.length; k++) {
		const c = out[k];
		if (inString) {
			result += c;
			if (c === "\\") {
				result += out[k + 1] ?? "";
				k++;
			} else if (c === "\"") inString = false;
			continue;
		}
		if (c === "\"") inString = true;
		if (c === ",") {
			let j = k + 1;
			while (j < out.length && /\s/.test(out[j])) j++;
			if (out[j] === "}" || out[j] === "]") {
				result += " ";
				continue;
			}
		}
		result += c;
	}
	return result;
}
// ../OpenTodo/web/src/lib/colourMath.ts
var toLin = (c) => c <= .04045 ? c / 12.92 : ((c + .055) / 1.055) ** 2.4;
var fromLin = (c) => c <= .0031308 ? 12.92 * c : 1.055 * Math.sign(c) * Math.abs(c) ** (1 / 2.4) - .055;
function rgbToLab({ r, g, b, a }) {
	const [lr, lg, lb] = [
		r,
		g,
		b
	].map(toLin);
	const l = Math.cbrt(.4122214708 * lr + .5363325363 * lg + .0514459929 * lb);
	const m = Math.cbrt(.2119034982 * lr + .6806995451 * lg + .1073969566 * lb);
	const s = Math.cbrt(.0883024619 * lr + .2817188376 * lg + .6299787005 * lb);
	return {
		L: .2104542553 * l + .793617785 * m - .0040720468 * s,
		A: 1.9779984951 * l - 2.428592205 * m + .4505937099 * s,
		B: .0259040371 * l + .7827717662 * m - .808675766 * s,
		alpha: a
	};
}
/** OKLab to gamma-encoded sRGB, unclamped (a channel outside 0 to 1 is out of gamut). */
function labToRgbRaw({ L, A, B, alpha }) {
	const l = (L + .3963377774 * A + .2158037573 * B) ** 3;
	const m = (L - .1055613458 * A - .0638541728 * B) ** 3;
	const s = (L - .0894841775 * A - 1.291485548 * B) ** 3;
	const [r, g, b] = [
		4.0767416621 * l - 3.3077115913 * m + .2309699292 * s,
		-1.2684380046 * l + 2.6097574011 * m - .3413193965 * s,
		-.0041960863 * l - .7034186147 * m + 1.707614701 * s
	].map(fromLin);
	return {
		r,
		g,
		b,
		a: alpha
	};
}
/** OKLab to sRGB, each channel clamped to the gamut (as the token resolver draws). */
function labToRgb(lab) {
	const { r, g, b, a } = labToRgbRaw(lab);
	const c = (x) => Math.min(1, Math.max(0, x));
	return {
		r: c(r),
		g: c(g),
		b: c(b),
		a
	};
}
function lchToLab(L, C, H, alpha = 1) {
	const h = (Number.isNaN(H) ? 0 : H) * Math.PI / 180;
	return {
		L,
		A: C * Math.cos(h),
		B: C * Math.sin(h),
		alpha
	};
}
function luminance({ r, g, b }) {
	return .2126 * toLin(r) + .7152 * toLin(g) + .0722 * toLin(b);
}
/** WCAG 2.x contrast ratio of two opaque colours. */
function ratioOf(a, b) {
	const [l1, l2] = [luminance(a), luminance(b)].sort((x, y) => y - x);
	return (l1 + .05) / (l2 + .05);
}
/** `fg` drawn over the opaque `bg`, as the browser composites (in gamma-encoded sRGB). */
function composite(fg, bg) {
	const a = fg.a;
	return {
		r: fg.r * a + bg.r * (1 - a),
		g: fg.g * a + bg.g * (1 - a),
		b: fg.b * a + bg.b * (1 - a),
		a: 1
	};
}
/** `#rrggbb` (lowercase or not) to sRGB; anything else throws. */
function hexToRgb(hex) {
	const m = /^#([0-9a-f]{6})$/i.exec(hex);
	if (!m) throw new Error(`not a #rrggbb colour: ${hex}`);
	const [r, g, b] = [
		0,
		2,
		4
	].map((i) => parseInt(m[1].slice(i, i + 2), 16) / 255);
	return {
		r,
		g,
		b,
		a: 1
	};
}
/** Euclidean OKLab distance × 100 (ΔE OK). */
function deltaE(x, y) {
	const a = rgbToLab(x);
	const b = rgbToLab(y);
	return Math.hypot(a.L - b.L, a.A - b.A, a.B - b.B) * 100;
}
// ../OpenTodo/web/src/lib/theme/tokens.ts
var HUES = [
	"red",
	"orange",
	"yellow",
	"lime",
	"green",
	"teal",
	"cyan",
	"blue",
	"indigo",
	"violet",
	"pink",
	"slate"
];
var TOKEN_GROUPS = {
	surfaces: [
		"canvas",
		"surface",
		"raised",
		"sunken",
		"pop",
		"hover",
		"selected",
		"selected-row",
		"sidebar"
	],
	text: [
		"text-strong",
		"text",
		"muted",
		"faint"
	],
	lines: [
		"border",
		"border-soft",
		"border-input",
		"line-strong"
	],
	accent: [
		"accent",
		"accent-hover",
		"on-accent",
		"accent-text",
		"accent-soft",
		"accent-soft-text",
		"focus"
	],
	status: [
		"success",
		"warning",
		"danger",
		"info"
	].flatMap((s) => [
		s,
		`${s}-soft`,
		`${s}-soft-text`
	]),
	priorities: [
		"p1",
		"p2",
		"p3",
		"p4"
	].flatMap((p) => [p, `${p}-soft`]),
	labels: HUES.map((h) => `hue-${h}`),
	other: [
		"scrim",
		"highlight",
		"highlight-text",
		"chart-base",
		"chart-seq-1",
		"chart-seq-2",
		"chart-seq-3",
		"chart-seq-4",
		"chart-seq-5"
	]
};
/** Every token name a document may set explicitly, in group order. */
var THEME_TOKENS = Object.values(TOKEN_GROUPS).flat();
/** The only token that may be translucent in a document. */
var ALPHA_TOKEN = "scrim";
/**
* Every custom property a resolved theme sets, without the `--ot-` prefix, in
* stylesheet names: the document tokens (a hue as its solid step) and the two
* derived steps of each hue.
*/
var CSS_TOKENS = [...THEME_TOKENS.filter((t) => !t.startsWith("hue-")), ...HUES.flatMap((h) => [
	`hue-${h}-solid`,
	`hue-${h}-soft`,
	`hue-${h}-text`
])];
/** The stylesheet name of a document token (`hue-red` is `hue-red-solid`). */
function cssName(token) {
	return token.startsWith("hue-") && !/-(solid|soft|text)$/.test(token) ? `${token}-solid` : token;
}
/** The five radius steps a theme may set (design D1), in px; today's scale. */
var RADIUS_STEPS = [
	"chip",
	"control",
	"card",
	"surface",
	"popover"
];
var DEFAULT_RADIUS = {
	chip: 6,
	control: 7,
	card: 8,
	surface: 10,
	popover: 12
};
/** The list text sizes a theme may choose, in px (design-system "Comfortable reading scale"). */
var LIST_SIZES = [
	13,
	14,
	15
];
/** The weights a theme may give task titles (400, the default, is the stylesheet's own). */
var TITLE_WEIGHTS = [
	400,
	500,
	600,
	700
];
/** The range of a theme's group tint (theme-group-tint): the share of a project's or section's colour in its group header, in percent. */
var GROUP_TINT = {
	min: 5,
	max: 50
};
/** Whether a value is a group tint a theme may set: a whole percent in GROUP_TINT. */
function isGroupTint(v) {
	return typeof v === "number" && Number.isInteger(v) && v >= GROUP_TINT.min && v <= GROUP_TINT.max;
}
/** The font stacks of the type families other than the bundled Inter (design D1). */
var FONT_STACKS = {
	system: "ui-sans-serif, system-ui, -apple-system, \"Segoe UI\", Roboto, \"Helvetica Neue\", Arial, sans-serif",
	serif: "ui-serif, Georgia, Cambria, \"Times New Roman\", Times, serif",
	mono: "ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, \"Liberation Mono\", \"Courier New\", monospace"
};
/** A font installed on the device, named by letters, digits, spaces and hyphens. */
var LOCAL_FONT = /^[A-Za-z0-9][A-Za-z0-9 -]{0,63}$/;
// ../OpenTodo/web/src/lib/theme/format.ts
/** The format this app reads and writes. */
var THEME_FORMAT = 1;
/** The largest document, in bytes of UTF-8 JSON. */
var MAX_THEME_BYTES = 16384;
var NUM = "(\\d+(?:\\.\\d+)?|\\.\\d+)";
var SP = "[ \\t]";
var OKLCH$2 = new RegExp(`^oklch\\(${SP}*${NUM}${SP}+${NUM}${SP}+${NUM}${SP}*(?:/${SP}*${NUM}${SP}*)?\\)$`);
var HEX = /^#[0-9a-fA-F]{6}([0-9a-fA-F]{2})?$/;
var ID = /^[a-z0-9-]{1,64}$/;
var TOKEN_NAME = /^[a-z0-9-]{1,40}$/;
var TOP_KEY = /^[A-Za-z][A-Za-z0-9]{0,39}$/;
var SEEDS_REQUIRED = [
	"canvas",
	"surface",
	"text",
	"accent"
];
/** How far outside 0..1 a channel may land and still count as inside the sRGB gamut (rounding of written values). */
var GAMUT_TOLERANCE = .001;
var KNOWN_KEYS = /* @__PURE__ */ new Set([
	"$schema",
	"opentodoTheme",
	"id",
	"name",
	"author",
	"licence",
	"source",
	"kind",
	"seeds",
	"tokens",
	"bar",
	"notes",
	"shape",
	"type",
	"titleWeight",
	"groupTint"
]);
var Refused = class extends Error {
	code;
	at;
	constructor(code, at) {
		super(`${code} at ${at}`);
		this.code = code;
		this.at = at;
	}
};
var fail = (code, at) => {
	throw new Refused(code, at);
};
var isObject = (v) => !!v && typeof v === "object" && !Array.isArray(v);
var chars = (s) => [...s].length;
var sorted = (o) => Object.keys(o).sort();
/**
* Checks a colour value. `alpha` allows transparency (the scrim only).
* Returns the code of the first rule it breaks, or null.
*/
function colourError(v, alpha = false) {
	if (typeof v !== "string") return "colour";
	const hex = HEX.exec(v);
	if (hex) return hex[1] && !alpha ? "alpha" : null;
	const m = OKLCH$2.exec(v);
	if (!m) return "colour";
	const [L, C, H] = [
		Number(m[1]),
		Number(m[2]),
		Number(m[3])
	];
	if (m[4] !== void 0) {
		if (!alpha) return "alpha";
		if (Number(m[4]) > 1) return "colour";
	}
	if (L > 1 || C > .4 || H > 360) return "colour";
	const { r, g, b } = labToRgbRaw(lchToLab(L, C, H));
	if (![
		r,
		g,
		b
	].every((x) => x >= -.001 && x <= 1.001)) return "gamut";
	return null;
}
function colour(v, at, alpha = false) {
	const e = colourError(v, alpha);
	if (e) fail(e, at);
}
function text$1(v, at, max, code = "text", min = 0) {
	if (typeof v !== "string" || chars(v) > max || chars(v.trim()) < min) fail(code, at);
}
function checkSeeds(v) {
	if (!isObject(v)) return fail("seeds", "seeds");
	for (const k of SEEDS_REQUIRED) if (!(k in v)) fail("seeds", `seeds.${k}`);
	for (const k of sorted(v)) {
		if (!TOKEN_NAME.test(k)) fail("seeds", `seeds.${k}`);
		colour(v[k], `seeds.${k}`);
	}
}
function checkTokens(v) {
	if (!isObject(v)) return fail("tokens", "tokens");
	for (const k of sorted(v)) {
		if (!TOKEN_NAME.test(k)) fail("tokens", `tokens.${k}`);
		colour(v[k], `tokens.${k}`, k === ALPHA_TOKEN);
	}
}
function checkNotes(v) {
	if (!isObject(v)) return fail("notes", "notes");
	for (const k of sorted(v)) if (k === "text") text$1(v.text, "notes.text", 500, "notes");
	else if (k === "adapted") {
		const a = v.adapted;
		if (!isObject(a)) return fail("notes", "notes.adapted");
		for (const t of sorted(a)) {
			if (!TOKEN_NAME.test(t)) fail("notes", `notes.adapted.${t}`);
			colour(a[t], `notes.adapted.${t}`);
		}
	} else fail("notes", `notes.${k}`);
}
function checkShape(v) {
	if (!isObject(v)) return fail("shape", "shape");
	for (const k of sorted(v)) {
		if (k !== "radius") fail("shape", `shape.${k}`);
		const r = v.radius;
		if (!isObject(r)) return fail("shape", "shape.radius");
		for (const s of sorted(r)) {
			const n = r[s];
			if (!RADIUS_STEPS.includes(s) || typeof n !== "number" || !Number.isInteger(n) || n < 0 || n > 20) fail("shape", `shape.radius.${s}`);
		}
	}
}
function checkType(v) {
	if (!isObject(v)) return fail("type", "type");
	for (const k of sorted(v)) if (k === "list") {
		if (!LIST_SIZES.includes(v.list)) fail("type", "type.list");
	} else if (k === "family") {
		const f = v.family;
		if (typeof f === "string") {
			if (![
				"inter",
				"system",
				"serif",
				"mono"
			].includes(f)) fail("type", "type.family");
		} else if (!isObject(f) || Object.keys(f).length !== 1 || typeof f.local !== "string" || !LOCAL_FONT.test(f.local)) fail("type", "type.family");
	} else fail("type", `type.${k}`);
}
/** Validates a parsed document (design D1). A document of a newer format is refused with `newer`. */
function validateTheme(value) {
	try {
		if (!isObject(value)) fail("json", "");
		const d = value;
		const v = d.opentodoTheme;
		if (typeof v !== "number" || !Number.isInteger(v) || v < 1) fail("version", "opentodoTheme");
		if (v > 1) fail("newer", "opentodoTheme");
		if (typeof d.id !== "string" || !ID.test(d.id)) fail("id", "id");
		text$1(d.name, "name", 60, "name", 1);
		text$1(d.author, "author", 120);
		text$1(d.licence, "licence", 120);
		if ("$schema" in d) text$1(d.$schema, "$schema", 300, "key");
		if ("source" in d) text$1(d.source, "source", 300);
		if (d.kind !== "light" && d.kind !== "dark") fail("kind", "kind");
		checkSeeds(d.seeds);
		if ("tokens" in d) checkTokens(d.tokens);
		if ("bar" in d) {
			const e = colourError(d.bar);
			if (e) fail(e === "colour" ? "bar" : e, "bar");
		}
		if ("notes" in d) checkNotes(d.notes);
		if ("shape" in d) checkShape(d.shape);
		if ("type" in d) checkType(d.type);
		if ("titleWeight" in d && !TITLE_WEIGHTS.includes(d.titleWeight)) fail("type", "titleWeight");
		if ("groupTint" in d && !isGroupTint(d.groupTint)) fail("tokens", "groupTint");
		for (const k of sorted(d)) if (!KNOWN_KEYS.has(k) && !TOP_KEY.test(k)) fail("key", k);
		return {
			ok: true,
			doc: migrate(d)
		};
	} catch (e) {
		if (e instanceof Refused) return {
			ok: false,
			error: e.code,
			path: e.at
		};
		throw e;
	}
}
/** Reads a document from its text: the size limit, then JSON, then the rules. @internal */
function parseTheme(source) {
	if (new TextEncoder().encode(source).length > 16384) return {
		ok: false,
		error: "size",
		path: ""
	};
	let value;
	try {
		value = JSON.parse(source);
	} catch {
		return {
			ok: false,
			error: "json",
			path: ""
		};
	}
	return validateTheme(value);
}
/**
* Brings a document of an older known format to the current one, step by step
* (design D2). Pure: the input is not changed. There is only format 1, so this is
* the identity; a step for format N → N+1 goes here when a key changes meaning.
*/
function migrate(doc) {
	return doc;
}
var reference_default = {
	mix: {
		"accent-hover": .86,
		"accent-soft-light": .1,
		"accent-soft-text-light": .8,
		"accent-focus-light": .85,
		"accent-soft-dark": .14,
		"accent-soft-text-dark": .8,
		"hue-soft-light": .14,
		"hue-text-light": .68,
		"hue-soft-dark": .22,
		"hue-text-dark": .78,
		"chart-seq-1": .16,
		"chart-seq-2": .49,
		"chart-seq-3": .66,
		"chart-seq-4": .82,
		"past": .55,
		"tint": .5
	},
	light: {
		"canvas": [
			.9789,
			.0029,
			264.54,
			1
		],
		"surface": [
			1,
			0,
			0,
			1
		],
		"raised": [
			.9757,
			0,
			0,
			1
		],
		"sunken": [
			.97,
			.0029,
			264.54,
			1
		],
		"pop": [
			1,
			0,
			0,
			1
		],
		"hover": [
			.9787,
			0,
			0,
			1
		],
		"selected": [
			.9333,
			.0046,
			258.33,
			1
		],
		"selected-row": [
			.9632,
			.0034,
			247.86,
			1
		],
		"sidebar": [
			.9789,
			.0029,
			264.54,
			1
		],
		"text-strong": [
			.1767,
			.0114,
			260.64,
			1
		],
		"text": [
			.1767,
			.0114,
			260.64,
			1
		],
		"muted": [
			.491,
			.0142,
			259.82,
			1
		],
		"faint": [
			.5145,
			.0133,
			260.64,
			1
		],
		"border": [
			.905,
			.0046,
			258.33,
			1
		],
		"border-soft": [
			.915,
			.0046,
			258.33,
			1
		],
		"border-input": [
			.62,
			.03,
			262,
			1
		],
		"line-strong": [
			.878,
			.0064,
			255.48,
			1
		],
		"accent": [
			.5081,
			.1049,
			165.61,
			1
		],
		"accent-hover": [
			.436966,
			.090214,
			165.61,
			1
		],
		"on-accent": [
			1,
			0,
			0,
			1
		],
		"accent-text": [
			.5081,
			.1049,
			165.61,
			1
		],
		"accent-soft": [
			.95081,
			.01049,
			165.6098,
			1
		],
		"accent-soft-text": [
			.40648,
			.08392,
			165.61,
			1
		],
		"focus": [
			.581885,
			.089165,
			165.61,
			1
		],
		"success": [
			.5081,
			.1049,
			165.61,
			1
		],
		"success-soft": [
			.9793,
			.0207,
			166.11,
			1
		],
		"success-soft-text": [
			.4318,
			.0865,
			166.91,
			1
		],
		"warning": [
			.4921,
			.1095,
			66.01,
			1
		],
		"warning-soft": [
			.9869,
			.0214,
			95.28,
			1
		],
		"warning-soft-text": [
			.4732,
			.1247,
			46.2,
			1
		],
		"danger": [
			.5283,
			.1796,
			27.4,
			1
		],
		"danger-soft": [
			.9705,
			.0129,
			17.38,
			1
		],
		"danger-soft-text": [
			.4437,
			.1613,
			26.9,
			1
		],
		"info": [
			.5071,
			.162,
			260.46,
			1
		],
		"info-soft": [
			.9771,
			.0125,
			236.62,
			1
		],
		"info-soft-text": [
			.4434,
			.1,
			240.79,
			1
		],
		"p1": [
			.5771,
			.2152,
			27.33,
			1
		],
		"p1-soft": [
			.9705,
			.0129,
			17.38,
			1
		],
		"p2": [
			.6461,
			.1943,
			41.12,
			1
		],
		"p2-soft": [
			.9796,
			.0158,
			73.68,
			1
		],
		"p3": [
			.5461,
			.2152,
			262.88,
			1
		],
		"p3-soft": [
			.9705,
			.0142,
			254.6,
			1
		],
		"p4": [
			.5544,
			.0407,
			257.42,
			1
		],
		"p4-soft": [
			.9842,
			.0034,
			247.86,
			1
		],
		"scrim": [
			.1288,
			.0406,
			264.7,
			.35
		],
		"highlight": [
			.9243,
			.1151,
			95.75,
			1
		],
		"highlight-text": [
			.2077,
			.0398,
			265.75,
			1
		],
		"chart-base": [
			.5081,
			.1049,
			165.61,
			1
		],
		"chart-seq-1": [
			.92232,
			.002128,
			260.6399,
			1
		],
		"chart-seq-2": [
			.758969,
			.051401,
			165.61,
			1
		],
		"chart-seq-3": [
			.675346,
			.069234,
			165.61,
			1
		],
		"chart-seq-4": [
			.596642,
			.086018,
			165.61,
			1
		],
		"chart-seq-5": [
			.5081,
			.1049,
			165.61,
			1
		],
		"hue-red-solid": [
			.5771,
			.2152,
			27.33,
			1
		],
		"hue-red-soft": [
			.940579,
			.02985,
			27.4169,
			1
		],
		"hue-red-text": [
			.392428,
			.146336,
			27.33,
			1
		],
		"hue-orange-solid": [
			.6461,
			.1943,
			41.12,
			1
		],
		"hue-orange-soft": [
			.949799,
			.02641,
			41.8649,
			1
		],
		"hue-orange-text": [
			.439348,
			.132124,
			41.12,
			1
		],
		"hue-yellow-solid": [
			.645,
			.1574,
			58.32,
			1
		],
		"hue-yellow-soft": [
			.9503,
			.022036,
			58.32,
			1
		],
		"hue-yellow-text": [
			.438815,
			.105748,
			57.3726,
			1
		],
		"hue-lime-solid": [
			.5322,
			.1405,
			131.59,
			1
		],
		"hue-lime-soft": [
			.934508,
			.01967,
			131.5899,
			1
		],
		"hue-lime-text": [
			.361896,
			.09554,
			131.59,
			1
		],
		"hue-green-solid": [
			.61,
			.1699,
			149.21,
			1
		],
		"hue-green-soft": [
			.9454,
			.023786,
			149.2099,
			1
		],
		"hue-green-text": [
			.4148,
			.115532,
			149.21,
			1
		],
		"hue-teal-solid": [
			.6002,
			.1038,
			184.7,
			1
		],
		"hue-teal-soft": [
			.944028,
			.014532,
			184.6999,
			1
		],
		"hue-teal-text": [
			.408136,
			.070584,
			184.7,
			1
		],
		"hue-cyan-solid": [
			.6089,
			.1109,
			221.72,
			1
		],
		"hue-cyan-soft": [
			.945246,
			.015526,
			221.7199,
			1
		],
		"hue-cyan-text": [
			.414052,
			.075412,
			221.72,
			1
		],
		"hue-blue-solid": [
			.5461,
			.2152,
			262.88,
			1
		],
		"hue-blue-soft": [
			.936454,
			.030128,
			262.88,
			1
		],
		"hue-blue-text": [
			.371348,
			.146336,
			262.88,
			1
		],
		"hue-indigo-solid": [
			.5106,
			.2301,
			276.97,
			1
		],
		"hue-indigo-soft": [
			.931484,
			.032214,
			276.97,
			1
		],
		"hue-indigo-text": [
			.347208,
			.156468,
			276.97,
			1
		],
		"hue-violet-solid": [
			.5413,
			.2466,
			293.01,
			1
		],
		"hue-violet-soft": [
			.935613,
			.033812,
			293.1794,
			1
		],
		"hue-violet-text": [
			.368084,
			.167688,
			293.01,
			1
		],
		"hue-pink-solid": [
			.5916,
			.218,
			.58,
			1
		],
		"hue-pink-soft": [
			.942824,
			.03052,
			.5801,
			1
		],
		"hue-pink-text": [
			.402288,
			.14824,
			.58,
			1
		],
		"hue-slate-solid": [
			.5544,
			.0407,
			257.42,
			1
		],
		"hue-slate-soft": [
			.937616,
			.005698,
			257.4199,
			1
		],
		"hue-slate-text": [
			.376992,
			.027676,
			257.42,
			1
		]
	},
	dark: {
		"canvas": [
			.1635,
			.034,
			269.55,
			1
		],
		"surface": [
			.1959,
			.036,
			269.55,
			1
		],
		"raised": [
			.2184,
			.038,
			269.55,
			1
		],
		"sunken": [
			.1824,
			.035,
			269.55,
			1
		],
		"pop": [
			.2271,
			.038,
			269.55,
			1
		],
		"hover": [
			.2141,
			.037,
			269.55,
			1
		],
		"selected": [
			.2728,
			.042,
			269.55,
			1
		],
		"selected-row": [
			.2389,
			.04,
			269.55,
			1
		],
		"sidebar": [
			.1635,
			.034,
			269.55,
			1
		],
		"text-strong": [
			.9576,
			.0087,
			264.52,
			1
		],
		"text": [
			.9576,
			.0087,
			264.52,
			1
		],
		"muted": [
			.7413,
			.0302,
			268.27,
			1
		],
		"faint": [
			.6696,
			.0328,
			267.07,
			1
		],
		"border": [
			.2928,
			.0437,
			268.95,
			1
		],
		"border-soft": [
			.2703,
			.0374,
			269.55,
			1
		],
		"border-input": [
			.6,
			.02,
			269.55,
			1
		],
		"line-strong": [
			.3335,
			.0495,
			269.5,
			1
		],
		"accent": [
			.5081,
			.1049,
			165.61,
			1
		],
		"accent-hover": [
			.436966,
			.090214,
			165.61,
			1
		],
		"on-accent": [
			1,
			0,
			0,
			1
		],
		"accent-text": [
			.7834,
			.1521,
			161.93,
			1
		],
		"accent-soft": [
			.27815,
			.031825,
			229.9291,
			1
		],
		"accent-soft-text": [
			.82672,
			.12168,
			161.93,
			1
		],
		"focus": [
			.7834,
			.1521,
			161.93,
			1
		],
		"success": [
			.7729,
			.1535,
			163.22,
			1
		],
		"success-soft": [
			.2621,
			.0487,
			172.55,
			1
		],
		"success-soft-text": [
			.8452,
			.1299,
			164.98,
			1
		],
		"warning": [
			.7665,
			.1303,
			73.04,
			1
		],
		"warning-soft": [
			.2791,
			.0742,
			45.64,
			1
		],
		"warning-soft-text": [
			.879,
			.1534,
			91.61,
			1
		],
		"danger": [
			.6986,
			.1576,
			23.81,
			1
		],
		"danger-soft": [
			.2575,
			.0886,
			26.04,
			1
		],
		"danger-soft-text": [
			.8077,
			.1035,
			19.57,
			1
		],
		"info": [
			.6988,
			.133,
			259.53,
			1
		],
		"info-soft": [
			.2935,
			.0632,
			243.16,
			1
		],
		"info-soft-text": [
			.8276,
			.1013,
			230.32,
			1
		],
		"p1": [
			.7106,
			.1661,
			22.22,
			1
		],
		"p1-soft": [
			.2575,
			.0886,
			26.04,
			.4
		],
		"p2": [
			.7576,
			.159,
			55.93,
			1
		],
		"p2-soft": [
			.2659,
			.0762,
			36.26,
			.4
		],
		"p3": [
			.7137,
			.1434,
			254.62,
			1
		],
		"p3-soft": [
			.2823,
			.0874,
			267.94,
			.4
		],
		"p4": [
			.5544,
			.0407,
			257.42,
			1
		],
		"p4-soft": [
			.2795,
			.0368,
			260.03,
			.4
		],
		"scrim": [
			0,
			0,
			0,
			.55
		],
		"highlight": [
			.4762,
			.1034,
			61.91,
			1
		],
		"highlight-text": [
			.9619,
			.058,
			95.62,
			1
		],
		"chart-base": [
			.7834,
			.1521,
			161.93,
			1
		],
		"chart-seq-1": [
			.271692,
			.035484,
			269.1833,
			1
		],
		"chart-seq-2": [
			.483775,
			.071157,
			176.166,
			1
		],
		"chart-seq-3": [
			.58365,
			.097382,
			168.8102,
			1
		],
		"chart-seq-4": [
			.67765,
			.122916,
			164.8101,
			1
		],
		"chart-seq-5": [
			.7834,
			.1521,
			161.93,
			1
		],
		"hue-red-solid": [
			.7106,
			.1661,
			22.22,
			1
		],
		"hue-red-soft": [
			.283862,
			.035939,
			339.3055,
			1
		],
		"hue-red-text": [
			.774268,
			.129558,
			22.22,
			1
		],
		"hue-orange-solid": [
			.7576,
			.159,
			55.93,
			1
		],
		"hue-orange-soft": [
			.294202,
			.019543,
			7.2215,
			1
		],
		"hue-orange-text": [
			.810928,
			.12402,
			55.93,
			1
		],
		"hue-yellow-solid": [
			.8369,
			.1644,
			84.43,
			1
		],
		"hue-yellow-soft": [
			.311648,
			.010037,
			70.7912,
			1
		],
		"hue-yellow-text": [
			.872782,
			.128232,
			84.43,
			1
		],
		"hue-lime-solid": [
			.8493,
			.2073,
			128.85,
			1
		],
		"hue-lime-soft": [
			.314376,
			.030188,
			162.6581,
			1
		],
		"hue-lime-text": [
			.882454,
			.161694,
			128.85,
			1
		],
		"hue-green-solid": [
			.8003,
			.1821,
			151.71,
			1
		],
		"hue-green-soft": [
			.303596,
			.036276,
			191.9842,
			1
		],
		"hue-green-text": [
			.844234,
			.142038,
			151.71,
			1
		],
		"hue-teal-solid": [
			.7845,
			.1325,
			181.91,
			1
		],
		"hue-teal-soft": [
			.30012,
			.040208,
			223.1342,
			1
		],
		"hue-teal-text": [
			.83191,
			.10335,
			181.91,
			1
		],
		"hue-cyan-solid": [
			.7971,
			.1339,
			211.53,
			1
		],
		"hue-cyan-soft": [
			.302892,
			.048975,
			238.8729,
			1
		],
		"hue-cyan-text": [
			.841738,
			.104442,
			211.53,
			1
		],
		"hue-blue-solid": [
			.7137,
			.1434,
			254.62,
			1
		],
		"hue-blue-soft": [
			.284544,
			.05758,
			261.435,
			1
		],
		"hue-blue-text": [
			.776686,
			.111852,
			254.62,
			1
		],
		"hue-indigo-solid": [
			.6801,
			.1583,
			276.93,
			1
		],
		"hue-indigo-soft": [
			.277152,
			.061221,
			273.7403,
			1
		],
		"hue-indigo-text": [
			.750478,
			.123474,
			276.93,
			1
		],
		"hue-violet-solid": [
			.709,
			.1592,
			293.54,
			1
		],
		"hue-violet-soft": [
			.28351,
			.060226,
			283.2266,
			1
		],
		"hue-violet-text": [
			.77302,
			.124176,
			293.54,
			1
		],
		"hue-pink-solid": [
			.7253,
			.1752,
			349.76,
			1
		],
		"hue-pink-soft": [
			.287096,
			.050364,
			318.5019,
			1
		],
		"hue-pink-text": [
			.785734,
			.136656,
			349.76,
			1
		],
		"hue-slate-solid": [
			.7107,
			.0351,
			256.79,
			1
		],
		"hue-slate-soft": [
			.283884,
			.034094,
			266.6826,
			1
		],
		"hue-slate-text": [
			.774346,
			.027378,
			256.79,
			1
		]
	}
};
// ../OpenTodo/web/src/ui/tokens/pairs.ts
/** The pairs a mode is measured against: every pair without a `mode`, and those of that mode. */
function pairsFor(pairs, mode) {
	return pairs.filter((p) => !p.mode || p.mode === mode);
}
var SURFACES = [
	"canvas",
	"surface",
	"raised",
	"sunken"
];
var TEXT = [
	"text-strong",
	"text",
	"muted",
	"faint"
];
var HUE_NAMES = [
	"red",
	"orange",
	"yellow",
	"lime",
	"green",
	"teal",
	"cyan",
	"blue",
	"indigo",
	"violet",
	"pink",
	"slate"
];
var text = (fg, bgs) => bgs.map((bg) => ({
	fg,
	bg,
	min: 4.5,
	kind: "text"
}));
var ui = (fg, bgs) => bgs.map((bg) => ({
	fg,
	bg,
	min: 3,
	kind: "ui"
}));
var PAIRS = [
	...TEXT.flatMap((fg) => text(fg, SURFACES)),
	...text("accent-text", [
		"canvas",
		"surface",
		"raised"
	]),
	...text("on-accent", ["accent", "accent-hover"]),
	...text("accent-soft-text", ["accent-soft"]),
	...[
		"success",
		"warning",
		"danger",
		"info"
	].flatMap((s) => [...text(s, [
		"canvas",
		"surface",
		"raised"
	]), ...text(`${s}-soft-text`, [`${s}-soft`])]),
	...text("highlight-text", ["highlight"]),
	...text("danger", ["danger-soft"]),
	...text("text-strong", ["accent-soft"]),
	...text("success", ["accent-soft"]),
	...[
		"text",
		"muted",
		"faint",
		"danger",
		"warning",
		"info",
		"accent-text"
	].flatMap((fg) => text(fg, ["accent-soft"])),
	...TEXT.flatMap((fg) => text(fg, ["sidebar"])),
	...ui("accent-text", ["sidebar"]),
	...TEXT.flatMap((fg) => text(fg, [
		"pop",
		"hover",
		"selected-row"
	])),
	...[
		"text-strong",
		"text",
		"muted"
	].flatMap((fg) => text(fg, ["selected"])),
	...[
		"danger",
		"warning",
		"info",
		"accent-text"
	].flatMap((fg) => text(fg, ["pop", "selected-row"])),
	...[
		"surface",
		"pop",
		"canvas"
	].map((bg) => ({
		fg: "line-strong",
		bg,
		min: 1.2,
		kind: "ui"
	})),
	...text("warning-soft-text", ["surface"]),
	...text("success-soft-text", ["surface"]),
	...ui("warning", ["surface", "accent-soft"]),
	...ui("success", ["surface", "accent-soft"]),
	...ui("border-input", [
		"canvas",
		"surface",
		"sunken"
	]),
	...[
		"canvas",
		"surface",
		"sunken",
		"raised"
	].map((bg) => ({
		fg: "border",
		bg,
		min: 1.1,
		kind: "ui"
	})),
	...[
		"canvas",
		"surface",
		"sunken",
		"raised"
	].map((bg) => ({
		fg: "border-soft",
		bg,
		min: 1.1,
		kind: "ui"
	})),
	...ui("focus", [
		"canvas",
		"surface",
		"raised"
	]),
	...ui("focus", ["selected-row"]),
	...[
		"p1",
		"p2",
		"p3",
		"p4"
	].flatMap((p) => ui(p, ["canvas", "surface"])),
	...HUE_NAMES.flatMap((h) => [
		...ui(`hue-${h}-solid`, ["surface"]),
		{
			fg: `hue-${h}-text`,
			bg: `hue-${h}-soft`,
			min: 4.5,
			kind: "chip"
		},
		...text("text-strong", [`hue-${h}-soft`]),
		...text("faint", [`hue-${h}-past`]),
		...ui(`hue-${h}-solid`, ["canvas"]),
		...[
			"text",
			"muted",
			"faint"
		].flatMap((fg) => text(fg, [`hue-${h}-tint`])),
		{
			fg: `hue-${h}-solid`,
			bg: "raised",
			min: 3,
			kind: "ui",
			mode: "dark"
		}
	])
];
Object.fromEntries(HUE_NAMES.flatMap((h) => [[`hue-${h}-past`, `color-mix(in oklab, var(--ot-hue-${h}-soft) 55%, var(--ot-surface))`], [`hue-${h}-tint`, `color-mix(in oklab, var(--ot-hue-${h}-soft) 50%, var(--ot-surface))`]]));
/**
* Glyphs and borders on the habit month history's cells (OpenSpec habits, design
* D4), checked by contrast.test.ts like PAIRS but kept out of the Colours story,
* whose swatches label every background in body text. Skipped (muted on sunken,
* border-input) and pending (accent-soft-text on accent-soft) are in PAIRS already.
*/
var GLYPH_PAIRS = [...ui("surface", ["success"]), ...ui("danger", ["danger-soft"])];
/** Minimums inside the high-contrast override: 7:1 for text and chips, 3:1 for everything else. */
var HIGH_TEXT = 7;
var HIGH_UI = 3;
[...PAIRS.map((p) => ({
	...p,
	min: p.kind === "ui" ? Math.max(p.min, HIGH_UI) : Math.max(p.min, HIGH_TEXT)
})), ...[
	"p1",
	"p2",
	"p3",
	"p4"
].flatMap((p) => ["canvas", "surface"].map((bg) => ({
	fg: p,
	bg,
	min: HIGH_TEXT,
	kind: "text"
})))];
// ../OpenTodo/web/src/ui/tokens/accents.ts
/** The seven tokens an accent sets, in light and dark. */
var ACCENT_TOKENS = [
	"accent",
	"accent-hover",
	"on-accent",
	"accent-text",
	"accent-soft",
	"accent-soft-text",
	"focus"
];
// ../OpenTodo/web/src/lib/accentDerive.ts
/**
* The mode tokens the accent pairs are measured on, as declared in index.css
* (`oklch(L C H)`); accentDerive.test.ts checks them against the stylesheet.
*/
var BASE_TOKENS = {
	light: {
		canvas: [
			.9789,
			.0029,
			264.54
		],
		surface: [
			1,
			0,
			0
		],
		raised: [
			.9757,
			0,
			0
		],
		pop: [
			1,
			0,
			0
		],
		"selected-row": [
			.9632,
			.0034,
			247.86
		],
		"text-strong": [
			.1767,
			.0114,
			260.64
		],
		text: [
			.1767,
			.0114,
			260.64
		],
		muted: [
			.491,
			.0142,
			259.82
		],
		faint: [
			.5145,
			.0133,
			260.64
		],
		danger: [
			.5283,
			.1796,
			27.4
		],
		warning: [
			.4921,
			.1095,
			66.01
		],
		info: [
			.5071,
			.162,
			260.46
		],
		success: [
			.5081,
			.1049,
			165.61
		],
		p1: [
			.5771,
			.2152,
			27.33
		]
	},
	dark: {
		canvas: [
			.1635,
			.034,
			269.55
		],
		surface: [
			.1959,
			.036,
			269.55
		],
		raised: [
			.2184,
			.038,
			269.55
		],
		pop: [
			.2271,
			.038,
			269.55
		],
		"selected-row": [
			.2389,
			.04,
			269.55
		],
		"text-strong": [
			.9576,
			.0087,
			264.52
		],
		text: [
			.9576,
			.0087,
			264.52
		],
		muted: [
			.7413,
			.0302,
			268.27
		],
		faint: [
			.6696,
			.0328,
			267.07
		],
		danger: [
			.6986,
			.1576,
			23.81
		],
		warning: [
			.7665,
			.1303,
			73.04
		],
		info: [
			.6988,
			.133,
			259.53
		],
		success: [
			.7729,
			.1535,
			163.22
		],
		p1: [
			.7106,
			.1661,
			22.22
		]
	}
};
/**
* The red guard (design D2 step 2): the smallest OKLab ΔE of the built-in Rose
* theme from the danger and priority-1 colours of each mode, its light accent in
* light and its accent text in dark, rounded down. A derived accent must be at
* least this far from both, in both modes. accentDerive.test.ts recomputes it.
*/
var RED_GUARD = {
	light: 4.13,
	dark: 2.72
};
BASE_TOKENS.light.danger[2];
var toBase = (t) => ({
	light: Object.fromEntries(Object.entries(t.light).map(([k, [L, C, H]]) => [k, lchToLab(L, C, H)])),
	dark: Object.fromEntries(Object.entries(t.dark).map(([k, [L, C, H]]) => [k, lchToLab(L, C, H)]))
});
toBase(BASE_TOKENS);
var DERIVED$1 = [...ACCENT_TOKENS, "sidebar"];
/** Every pair of the contrast check with an accent-derived token on either side (the sidebar mixes the accent in). */
var ACCENT_PAIRS = [...PAIRS, ...GLYPH_PAIRS].filter((p) => DERIVED$1.includes(p.fg) || DERIVED$1.includes(p.bg));
var BUTTON$1 = [
	"accent",
	"accent-hover",
	"on-accent"
];
/** The pairs of the dark button alone (white on the accent and its hover). */
var BUTTON_PAIRS = ACCENT_PAIRS.filter((p) => BUTTON$1.includes(p.fg) && BUTTON$1.includes(p.bg));
ACCENT_PAIRS.filter((p) => !BUTTON_PAIRS.includes(p));
// ../OpenTodo/web/src/lib/theme/derive.ts
/** Bumped when a derivation step changes, so devices re-derive their cached themes. */
var DERIVE_VERSION = 1;
var REF = reference_default;
var MIX$1 = REF.mix;
var STEP = .005;
var MAX_STEPS = 200;
/** Below this chroma a seed counts as neutral: it takes OpenTodo's tint. */
var NEUTRAL = .01;
var ALL_PAIRS = [...PAIRS, ...GLYPH_PAIRS];
var WHITE = {
	L: 1,
	C: 0,
	H: 0,
	a: 1
};
var BLACK = {
	L: 0,
	C: 0,
	H: 0,
	a: 1
};
var STATUS = [
	"success",
	"warning",
	"danger",
	"info"
];
/** Tokens that keep their own pairs on other units' soft fills (State.pairs). */
var FOLLOWERS = /* @__PURE__ */ new Set([
	"text-strong",
	"text",
	"muted",
	"faint",
	...STATUS
]);
var r4 = (n) => Math.round(n * 1e4) / 1e4;
var r2 = (n) => Math.round(n * 100) / 100;
/** Rounds to what is written: L and C to 4 places, the hue to 2, alpha to 2. */
var q = (c) => ({
	L: r4(Math.min(1, Math.max(0, c.L))),
	C: r4(Math.max(0, c.C)),
	H: r2((c.H % 360 + 360) % 360),
	a: r2(Math.min(1, Math.max(0, c.a)))
});
function toLab(c) {
	return lchToLab(c.L, c.C, c.H, c.a);
}
function fromLab({ L, A, B, alpha }) {
	const C = Math.hypot(A, B);
	return {
		L,
		C,
		H: C < 1e-4 ? 0 : (Math.atan2(B, A) * 180 / Math.PI + 360) % 360,
		a: alpha
	};
}
var rgbCache = /* @__PURE__ */ new WeakMap();
function rgbOf(c) {
	let x = rgbCache.get(c);
	if (!x) rgbCache.set(c, x = labToRgb(toLab(c)));
	return x;
}
var lumCache = /* @__PURE__ */ new WeakMap();
function lum(x) {
	let l = lumCache.get(x);
	if (l === void 0) lumCache.set(x, l = luminance(x));
	return l;
}
/** WCAG contrast of two opaque colours (colourMath's ratioOf, with the luminance kept). */
function contrast(a, b) {
	const x = lum(a);
	const y = lum(b);
	return x > y ? (x + .05) / (y + .05) : (y + .05) / (x + .05);
}
/** Formats a value as the stylesheet writes one. */
function formatLch(c) {
	return c.a < 1 ? `oklch(${c.L} ${c.C} ${c.H} / ${c.a})` : `oklch(${c.L} ${c.C} ${c.H})`;
}
var OKLCH$1 = /^oklch\(\s*([\d.]+)\s+([\d.]+)\s+([\d.]+)\s*(?:\/\s*([\d.]+)\s*)?\)$/;
/** Reads a value of the document grammar (format.ts has validated it). */
function parseColour(v) {
	const m = OKLCH$1.exec(v);
	if (m) return {
		L: Number(m[1]),
		C: Number(m[2]),
		H: Number(m[3]),
		a: m[4] === void 0 ? 1 : Number(m[4])
	};
	const rgb = hexToRgb(v.slice(0, 7));
	const a = v.length === 9 ? parseInt(v.slice(7), 16) / 255 : 1;
	return q({
		...fromLab(rgbToLab(rgb)),
		a
	});
}
var LIN_LO = -GAMUT_TOLERANCE / 12.92;
var LIN_HI = toLin(1 + GAMUT_TOLERANCE);
function linearInGamut({ L, A, B }) {
	const l = (L + .3963377774 * A + .2158037573 * B) ** 3;
	const m = (L - .1055613458 * A - .0638541728 * B) ** 3;
	const s = (L - .0894841775 * A - 1.291485548 * B) ** 3;
	const r = 4.0767416621 * l - 3.3077115913 * m + .2309699292 * s;
	const g = -1.2684380046 * l + 2.6097574011 * m - .3413193965 * s;
	const b = -.0041960863 * l - .7034186147 * m + 1.707614701 * s;
	return r >= LIN_LO && r <= LIN_HI && g >= LIN_LO && g <= LIN_HI && b >= LIN_LO && b <= LIN_HI;
}
/**
* The colour of lightness L at the hue and at most the chroma of `c` that sRGB can
* show, rounded. A colour that does not move keeps its chroma: the browser clips it
* as the contrast check does, so OpenTodo's own values stay exactly as written.
*/
function fit(c, L = c.L) {
	if (L === c.L) return q(c);
	const inGamut = (C) => linearInGamut(lchToLab(L, C, c.H));
	let C = c.C;
	if (!inGamut(C)) {
		let lo = 0;
		let hi = C;
		for (let i = 0; i < 24; i++) {
			const mid = (lo + hi) / 2;
			if (inGamut(mid)) lo = mid;
			else hi = mid;
		}
		C = lo;
	}
	return q({
		L,
		C,
		H: c.H,
		a: c.a
	});
}
/** `color-mix(in oklch, x p, y)` with an achromatic y (black or white): the hue of x. */
function mixToward(x, p, y) {
	return q({
		L: x.L * p + y.L * (1 - p),
		C: x.C * p,
		H: x.H,
		a: 1
	});
}
/** `color-mix(in oklab, x p, y)` of two opaque colours. */
function mixLabRaw(x, p, y) {
	const a = toLab(x);
	const b = toLab(y);
	return fromLab({
		L: a.L * p + b.L * (1 - p),
		A: a.A * p + b.A * (1 - p),
		B: a.B * p + b.B * (1 - p),
		alpha: 1
	});
}
var mixLab = (x, p, y) => q(mixLabRaw(x, p, y));
/** A neutral token carried from its OpenTodo anchor `rA` onto the theme's anchor `a`. */
function carryNeutral(r, rA, a) {
	const L = r.L + (a.L - rA.L);
	if (a.C < NEUTRAL) return {
		L,
		C: r.C,
		H: r.H,
		a: r.a
	};
	return {
		L,
		C: Math.max(0, a.C + r.C - rA.C),
		H: a.H,
		a: r.a
	};
}
/** A coloured token carried from its OpenTodo anchor `rA` onto `a`: lightness offset, chroma ratio, hue offset. */
function carryHue(r, rA, a, rL = rA, l = a) {
	const k = rA.C > NEUTRAL ? Math.min(2, Math.max(0, a.C / rA.C)) : 1;
	return {
		L: r.L + (l.L - rL.L),
		C: r.C * k,
		H: a.C < NEUTRAL ? r.H : r.H + (a.H - rA.H),
		a: r.a
	};
}
function ratio(get, fg, bg) {
	const f = get(fg);
	const b = get(bg);
	if (!f || !b) return null;
	const opaque = (c) => {
		const x = rgbOf(c);
		if (c.a >= 1) return x;
		const s = get("surface");
		return composite(x, s && s.a >= 1 ? rgbOf(s) : {
			r: 1,
			g: 1,
			b: 1,
			a: 1
		});
	};
	const back = opaque(b);
	const front = rgbOf(f);
	return contrast(f.a >= 1 ? front : composite(front, back), back);
}
/** The derivation state: the values so far, which are explicit, and the pairs of each token. */
var State = class {
	kind;
	v = /* @__PURE__ */ new Map();
	fixed = /* @__PURE__ */ new Set();
	adjusted = /* @__PURE__ */ new Set();
	constructor(kind) {
		this.kind = kind;
	}
	past = /* @__PURE__ */ new Map();
	pairsOf = /* @__PURE__ */ new Map();
	get = (n) => {
		if (n.endsWith("-past")) {
			const soft = this.v.get(n.slice(0, -5) + "-soft");
			const surface = this.v.get("surface");
			if (!soft || !surface) return void 0;
			const hit = this.past.get(n);
			if (hit && hit.soft === soft && hit.surface === surface) return hit.c;
			const c = mixLabRaw(soft, MIX$1.past, surface);
			this.past.set(n, {
				soft,
				surface,
				c
			});
			return c;
		}
		return this.v.get(n);
	};
	/** Sets a derived value; an explicit one is kept. */
	set(n, c) {
		if (!this.fixed.has(n)) this.v.set(n, c);
	}
	/**
	* The pairs a unit answers for: those with one of its tokens on either side,
	* except a tone or status colour of another unit drawn on its soft step (a tone on
	* the accent's or a label's soft fill): that one moves itself instead.
	*/
	pairs(names) {
		const key = names.join(" ");
		let got = this.pairsOf.get(key);
		if (got) return got;
		const all = new Set(names.flatMap((n) => n.startsWith("hue-") && n.endsWith("-soft") ? [n, n.replace(/-soft$/, "-past")] : [n]));
		got = pairsFor(ALL_PAIRS, this.kind).filter((p) => all.has(p.fg) || all.has(p.bg) && !FOLLOWERS.has(p.fg));
		this.pairsOf.set(key, got);
		return got;
	}
	passes(pairs) {
		return pairs.every((p) => {
			const r = ratio(this.get, p.fg, p.bg);
			return r === null || r + 1e-9 >= p.min;
		});
	}
	ref(n) {
		const [L, C, H, a] = REF[this.kind][n];
		return {
			L,
			C,
			H,
			a
		};
	}
};
/** The lightness nearest `from` (in STEP steps, `first` direction first on a tie) at which `ok` holds. */
function nearest(from, first, ok) {
	for (let k = 0; k <= MAX_STEPS; k++) for (const dir of k === 0 ? [0] : [first, -first]) {
		const L = from + dir * k * STEP;
		if (L < 0 || L > 1) continue;
		if (ok(L)) return L;
	}
	return null;
}
function search(s, u) {
	const start = fit(u.start());
	const pairs = s.pairs(u.names);
	u.build(start);
	if (s.fixed.has(u.base) || s.passes(pairs)) return;
	const dir = s.kind === "light" ? -1 : 1;
	const L = nearest(start.L, dir, (l) => {
		u.build(fit(start, l));
		return s.passes(pairs);
	});
	u.build(L === null ? start : fit(start, L));
	if (L !== null) s.adjusted.add(u.base);
}
function single(s, name, start) {
	return {
		names: [name],
		base: name,
		start,
		build: (c) => s.set(name, c)
	};
}
/** Steps 1 to 3 and 5 to 6 of design D3, as search units in order. */
function units(s, seeds) {
	const light = s.kind === "light";
	const out = [];
	out.push(single(s, "text", () => seeds.text));
	for (const t of [
		"text-strong",
		"muted",
		"faint"
	]) out.push(single(s, t, () => carryNeutral(s.ref(t), s.ref("text"), s.get("text"))));
	for (const t of [
		"border",
		"border-soft",
		"line-strong",
		"border-input"
	]) out.push(single(s, t, () => carryNeutral(s.ref(t), s.ref("surface"), s.get("surface"))));
	for (const st of STATUS) out.push({
		names: [
			st,
			`${st}-soft`,
			`${st}-soft-text`
		],
		base: st,
		start: () => seeds[st] ?? s.ref(st),
		build: (c) => {
			s.set(st, c);
			const base = s.get(st);
			s.set(`${st}-soft`, fit(carryHue(s.ref(`${st}-soft`), s.ref(st), base, s.ref("surface"), s.get("surface"))));
			s.set(`${st}-soft-text`, fit(carryHue(s.ref(`${st}-soft-text`), s.ref(st), base)));
		}
	});
	for (const h of HUES) {
		const solid = `hue-${h}-solid`;
		out.push({
			names: [
				solid,
				`hue-${h}-soft`,
				`hue-${h}-text`
			],
			base: solid,
			start: () => s.ref(solid),
			build: (c) => {
				s.set(solid, c);
				const base = s.get(solid);
				s.set(`hue-${h}-soft`, mixLab(base, light ? MIX$1["hue-soft-light"] : MIX$1["hue-soft-dark"], s.get(light ? "surface" : "canvas")));
				s.set(`hue-${h}-text`, mixToward(base, light ? MIX$1["hue-text-light"] : MIX$1["hue-text-dark"], light ? BLACK : WHITE));
			}
		});
	}
	for (const [p, a] of Object.entries({
		p1: "danger",
		p2: "hue-orange-solid",
		p3: "info",
		p4: "hue-slate-solid"
	})) out.push({
		names: [p, `${p}-soft`],
		base: p,
		start: () => carryHue(s.ref(p), s.ref(a), s.get(a)),
		build: (c) => {
			s.set(p, c);
			s.set(`${p}-soft`, fit(carryHue(s.ref(`${p}-soft`), s.ref(p), s.get(p), s.ref("surface"), s.get("surface"))));
		}
	});
	return out;
}
var ACCENT_FAMILY = [
	"accent",
	"accent-hover",
	"on-accent",
	"accent-text",
	"accent-soft",
	"accent-soft-text",
	"focus",
	"chart-base"
];
var BUTTON = [
	"accent",
	"accent-hover",
	"on-accent"
];
/** Sets the accent family from the button, the text on it and (in dark) the accent text, as the stylesheet mixes them. */
function buildAccent(s, button, on, text) {
	const surface = s.get("surface");
	s.set("accent", button);
	const b = s.get("accent");
	s.set("accent-hover", mixToward(b, MIX$1["accent-hover"], BLACK));
	s.set("on-accent", on);
	if (s.kind === "light") {
		s.set("accent-text", b);
		s.set("accent-soft", mixLab(b, MIX$1["accent-soft-light"], surface));
		s.set("accent-soft-text", mixToward(b, MIX$1["accent-soft-text-light"], BLACK));
		s.set("focus", mixToward(b, MIX$1["accent-focus-light"], WHITE));
		s.set("chart-base", b);
		return;
	}
	s.set("accent-text", text);
	const t = s.get("accent-text");
	s.set("accent-soft", mixLab(t, MIX$1["accent-soft-dark"], surface));
	s.set("accent-soft-text", mixToward(t, MIX$1["accent-soft-text-dark"], WHITE));
	s.set("focus", t);
	s.set("chart-base", t);
}
/** The pairs the accent answers for (a tone or status colour on its soft step moves itself instead). */
var accentPairs = (s) => s.pairs(ACCENT_FAMILY);
/** Whether an accent keeps the red guard's distance from the theme's danger and priority-1 colours. */
function farFromRed(s, c) {
	const x = rgbOf(c);
	return Math.min(deltaE(x, rgbOf(s.get("danger"))), deltaE(x, rgbOf(s.get("p1")))) >= RED_GUARD[s.kind];
}
/**
* Step 4: the accent. The button keeps the seed's hue and moves its lightness until
* the text on it (white, or the theme's darkest colour, whichever needs the smaller
* move) passes; in dark the accent text is the seed when it already reads on the
* surfaces, else OpenTodo's step above the button, lifted until every accent pair
* passes. A red accent turns away from danger until it keeps the red guard.
*/
function deriveAccentFamily(s, seed) {
	const pairs = accentPairs(s);
	const buttonPairs = pairs.filter((p) => BUTTON.includes(p.fg) && BUTTON.includes(p.bg));
	const textPairs = pairs.filter((p) => !buttonPairs.includes(p));
	const dark = s.kind === "light" ? s.get("text") : s.get("canvas");
	const onChoices = s.fixed.has("on-accent") ? [s.get("on-accent")] : [WHITE, dark];
	const dangerH = s.get("danger").H;
	const turnDir = (seed.H - dangerH + 540) % 360 - 180 >= 0 ? 1 : -1;
	const light = s.kind === "light";
	for (let turn = 0; turn <= 180; turn += seed.C < NEUTRAL ? 181 : 1) {
		const at = fit({
			...seed,
			H: (seed.H + turnDir * turn + 360) % 360
		});
		let best = null;
		for (const on of onChoices) {
			const check = light ? pairs : buttonPairs;
			const ok = (b) => {
				buildAccent(s, b, on, light ? b : at);
				return s.passes(check);
			};
			const L = s.fixed.has("accent") ? ok(s.get("accent")) ? at.L : null : nearest(at.L, on === WHITE ? -1 : 1, (l) => ok(fit(at, l)));
			if (L === null) continue;
			const move = Math.abs(L - at.L);
			if (!best || move < best.move - 1e-9) best = {
				b: fit(at, L),
				on,
				move
			};
		}
		if (!best) continue;
		let text = best.b;
		if (!light) {
			buildAccent(s, best.b, best.on, at);
			const start = s.passes(textPairs) ? at : fit(carryHue(s.ref("accent-text"), s.ref("accent"), at));
			const ok = (t) => {
				buildAccent(s, best.b, best.on, t);
				return s.passes(textPairs);
			};
			const L = s.fixed.has("accent-text") ? ok(start) ? start.L : null : nearest(start.L, 1, (l) => ok(fit(start, l)));
			if (L === null) continue;
			text = fit(start, L);
		}
		buildAccent(s, best.b, best.on, text);
		if (!farFromRed(s, s.get(light ? "accent" : "accent-text"))) continue;
		if (turn > 0 || best.move > 0) s.adjusted.add("accent");
		return;
	}
	buildAccent(s, seed, onChoices[0], seed);
}
/** Step 1: surfaces from the canvas and surface seeds; seeds in the middle band move out of it until text can read. */
function surfaces(s, seeds) {
	for (const n of ["canvas", "surface"]) s.set(n, seeds[n]);
	for (const n of [
		"raised",
		"pop",
		"hover"
	]) s.set(n, fit(carryNeutral(s.ref(n), s.ref("surface"), s.get("surface"))));
	for (const n of [
		"sunken",
		"selected",
		"selected-row"
	]) s.set(n, fit(carryNeutral(s.ref(n), s.ref("canvas"), s.get("canvas"))));
	s.set("sidebar", s.get("canvas"));
}
/** Whether some text lightness at the text seed's hue reaches its pairs on the theme's surfaces. */
function textCanRead(s, seed) {
	const pairs = s.pairs(["text"]).filter((p) => [
		"canvas",
		"surface",
		"raised",
		"sunken",
		"pop",
		"hover",
		"selected-row",
		"selected",
		"sidebar"
	].includes(p.bg));
	const ok = (l) => {
		s.set("text", fit(seed, l));
		return s.passes(pairs);
	};
	return nearest(seed.L, s.kind === "light" ? -1 : 1, ok) !== null;
}
/** Derives every token of a valid document (design D3). Deterministic; never moves an explicit value. */
function deriveTheme(doc) {
	const s = new State(doc.kind);
	for (const [k, v] of Object.entries(doc.tokens ?? {})) {
		const n = cssName(k);
		if (!CSS_TOKENS.includes(n)) continue;
		s.v.set(n, parseColour(v));
		s.fixed.add(n);
	}
	const seeds = {};
	for (const [k, v] of Object.entries(doc.seeds)) if (typeof v === "string") seeds[k] = parseColour(v);
	for (let i = 0; i < 40; i++) {
		surfaces(s, seeds);
		if (textCanRead(s, seeds.text)) break;
		const d = doc.kind === "light" ? .02 : -.02;
		for (const n of ["canvas", "surface"]) if (!s.fixed.has(n)) seeds[n] = fit(seeds[n], Math.min(1, Math.max(0, seeds[n].L + d)));
		s.adjusted.add("surface");
	}
	surfaces(s, seeds);
	const list = units(s, seeds);
	for (const u of list) search(s, u);
	deriveAccentFamily(s, seeds.accent);
	const rest = () => [{
		names: ["highlight", "highlight-text"],
		base: "highlight-text",
		start: () => carryHue(s.ref("highlight-text"), s.ref("text"), s.get("text")),
		build: (c) => {
			s.set("highlight", fit(carryHue(s.ref("highlight"), s.ref("warning"), s.get("warning"), s.ref("surface"), s.get("surface"))));
			s.set("highlight-text", c);
		}
	}];
	s.set("scrim", s.ref("scrim"));
	for (const u of rest()) search(s, u);
	for (let pass = 0; pass < 3; pass++) {
		let moved = false;
		for (const u of [...list, ...rest()]) {
			if (s.fixed.has(u.base) || s.passes(s.pairs(u.names))) continue;
			search(s, u);
			moved = true;
		}
		if (!s.passes(accentPairs(s))) {
			deriveAccentFamily(s, seeds.accent);
			moved = true;
		}
		if (!moved) break;
	}
	const surface = s.get("surface");
	const base = s.get("chart-base");
	s.set("chart-seq-1", mixLab(s.get("faint"), MIX$1["chart-seq-1"], surface));
	for (const n of [
		2,
		3,
		4
	]) s.set(`chart-seq-${n}`, mixLab(base, MIX$1[`chart-seq-${n}`], surface));
	s.set("chart-seq-5", base);
	const tokens = {};
	for (const n of CSS_TOKENS) tokens[n] = formatLch(s.get(n));
	const hex = (c) => "#" + [rgbOf(c)].map(({ r, g, b }) => [
		r,
		g,
		b
	].map((x) => Math.round(x * 255).toString(16).padStart(2, "0")).join(""))[0];
	return {
		id: doc.id,
		kind: doc.kind,
		tokens,
		bar: doc.bar ? hex(parseColour(doc.bar)) : hex(s.get(doc.kind === "light" ? "accent" : "canvas")),
		...doc.shape?.radius ? { radius: radiusScale(doc.shape.radius) } : {},
		...fontOf(doc),
		adjusted: [...s.adjusted].sort()
	};
}
/** A partial radius scale filled by keeping today's proportions to the nearest given step (design D1). */
function radiusScale(given) {
	const known = RADIUS_STEPS.filter((k) => typeof given[k] === "number");
	const out = {};
	RADIUS_STEPS.forEach((k, i) => {
		if (typeof given[k] === "number") {
			out[k] = given[k];
			return;
		}
		if (!known.length) {
			out[k] = DEFAULT_RADIUS[k];
			return;
		}
		const near = [...known].sort((a, b) => Math.abs(RADIUS_STEPS.indexOf(a) - i) - Math.abs(RADIUS_STEPS.indexOf(b) - i))[0];
		out[k] = Math.min(20, Math.max(0, Math.round(DEFAULT_RADIUS[k] * given[near] / DEFAULT_RADIUS[near])));
	});
	return out;
}
function fontOf(doc) {
	const f = doc.type?.family;
	const font = !f || f === "inter" ? void 0 : typeof f === "string" ? FONT_STACKS[f] : `"${f.local}", ${FONT_STACKS.system}`;
	const list = doc.type?.list === 14 || doc.type?.list === 15 ? doc.type.list : void 0;
	const titleWeight = doc.titleWeight === 500 || doc.titleWeight === 600 || doc.titleWeight === 700 ? doc.titleWeight : void 0;
	const groupTint = isGroupTint(doc.groupTint) ? doc.groupTint : void 0;
	return {
		...font ? { font } : {},
		...list ? { list } : {},
		...titleWeight ? { titleWeight } : {},
		...groupTint ? { groupTint } : {}
	};
}
// ../OpenTodo/web/src/lib/theme/check.ts
var MIX = reference_default.mix;
/** The derived hue steps of pairs.ts DERIVED_TOKENS: the soft fill mixed towards a surface. */
var DERIVED = {
	past: {
		ratio: MIX.past,
		base: "surface"
	},
	tint: {
		ratio: MIX.tint,
		base: "surface"
	}
};
var OKLCH = /^oklch\(\s*([\d.]+)\s+([\d.]+)\s+([\d.]+)\s*(?:\/\s*([\d.]+)\s*)?\)$/;
function lab(v) {
	const m = OKLCH.exec(v);
	if (m) return lchToLab(Number(m[1]), Number(m[2]), Number(m[3]), m[4] === void 0 ? 1 : Number(m[4]));
	return {
		...rgbToLab(hexToRgb(v.slice(0, 7))),
		alpha: v.length === 9 ? parseInt(v.slice(7), 16) / 255 : 1
	};
}
/** Every failing pair of a resolved theme, in the order of pairs.ts. */
function checkTheme(t, pairs = [...PAIRS, ...GLYPH_PAIRS]) {
	const cache = /* @__PURE__ */ new Map();
	const get = (n) => {
		let c = cache.get(n);
		if (c) return c;
		const derived = /^(hue-[a-z]+)-(past|tint)$/.exec(n);
		if (derived) {
			const own = derived[2] === "tint" && t.groupTint ? t.groupTint / 100 : void 0;
			const { ratio: r, base } = own === void 0 ? DERIVED[derived[2]] : {
				ratio: own,
				base: "surface"
			};
			const s = get(`${derived[1]}-${own === void 0 ? "soft" : "solid"}`);
			const u = get(base);
			c = {
				L: s.L * r + u.L * (1 - r),
				A: s.A * r + u.A * (1 - r),
				B: s.B * r + u.B * (1 - r),
				alpha: 1
			};
		} else {
			const v = t.tokens[n];
			if (!v) throw new Error(`checkTheme: theme ${t.id} has no token ${n}`);
			c = lab(v);
		}
		cache.set(n, c);
		return c;
	};
	const white = {
		r: 1,
		g: 1,
		b: 1,
		a: 1
	};
	const opaque = (n) => {
		const c = labToRgb(get(n));
		if (c.a >= 1) return c;
		const s = labToRgb(get("surface"));
		return composite(c, s.a >= 1 ? s : composite(s, white));
	};
	const out = [];
	for (const p of pairsFor(pairs, t.kind)) {
		const back = opaque(p.bg);
		const front = labToRgb(get(p.fg));
		const ratio = ratioOf(front.a >= 1 ? front : composite(front, back), back);
		if (ratio + 1e-9 < p.min) out.push({
			theme: t.id,
			fg: p.fg,
			bg: p.bg,
			kind: p.kind,
			ratio,
			min: p.min
		});
	}
	return out;
}
// ../OpenTodo/web/src/lib/theme/fragment.ts
/** The value of `name` in a fragment (with or without its `#`), or null. Values are taken as written. */
function fragmentParam(hash, name) {
	const fragment = hash.replace(/^#/, "");
	if (!fragment) return null;
	for (const part of fragment.split("&")) {
		const eq = part.indexOf("=");
		if (eq > 0 && part.slice(0, eq) === name) return part.slice(eq + 1);
	}
	return null;
}
// ../OpenTodo/web/src/lib/theme/link.ts
/** The link version this app writes and reads. */
var THEME_LINK_VERSION = 1;
/** The longest payload read, in characters. */
var MAX_LINK_PAYLOAD = 65536;
/** The most decompressed JSON read, in bytes; decompression stops there. */
var MAX_LINK_JSON = 40960;
var PAYLOAD = /^(\d+)\.([A-Za-z0-9_-]+)$/;
function toBase64url(bytes) {
	let bin = "";
	for (let i = 0; i < bytes.length; i += 32768) bin += String.fromCharCode(...bytes.subarray(i, i + 32768));
	return btoa(bin).replace(/\+/g, "-").replace(/\//g, "_").replace(/=+$/, "");
}
function fromBase64url(text) {
	if (text.length % 4 === 1) return null;
	try {
		const bin = atob(text.replace(/-/g, "+").replace(/_/g, "/") + "=".repeat((4 - text.length % 4) % 4));
		const out = new Uint8Array(bin.length);
		for (let i = 0; i < bin.length; i++) out[i] = bin.charCodeAt(i);
		return out;
	} catch {
		return null;
	}
}
var canCompress = () => typeof CompressionStream === "function" && typeof DecompressionStream === "function";
function streamOf(bytes) {
	return new ReadableStream({ start(c) {
		c.enqueue(bytes);
		c.close();
	} });
}
/** The platform's (de)compression as a byte transform (the DOM types disagree on the buffer's type). */
var deflateRaw = (way) => way === "compress" ? new CompressionStream("deflate-raw") : new DecompressionStream("deflate-raw");
async function collect(stream, cap = 1e400) {
	const reader = stream.getReader();
	const parts = [];
	let size = 0;
	for (;;) {
		const { done, value } = await reader.read();
		if (done) break;
		size += value.length;
		if (size > cap) {
			await reader.cancel().catch(() => void 0);
			return "too-large";
		}
		parts.push(value);
	}
	const out = new Uint8Array(size);
	let at = 0;
	for (const p of parts) {
		out.set(p, at);
		at += p.length;
	}
	return out;
}
/** Whether these documents can travel in one link: one theme, or one light and one dark. */
function linkableKinds(docs) {
	if (docs.length === 1) return true;
	return docs.length === 2 && docs[0].kind !== docs[1].kind;
}
/** The payload of a link holding these documents (`1.<base64url>`). */
async function encodeThemePayload(docs) {
	if (!linkableKinds(docs)) throw new Error("A theme link holds one theme, or one light and one dark theme.");
	if (!canCompress()) throw new Error("This browser cannot make theme links.");
	return `1.${toBase64url(await collect(streamOf(new TextEncoder().encode(JSON.stringify(docs))).pipeThrough(deflateRaw("compress"))))}`;
}
/** A theme link: `base` (any address, its own fragment dropped) with `#t=<payload>`. */
async function encodeThemeLink(docs, base) {
	return `${base.split("#")[0]}#t=${await encodeThemePayload(docs)}`;
}
/** The `t` parameter of a text's fragment, when the text is one http(s) address that has one. */
function themePayloadOf(text) {
	const s = text.trim();
	if (!/^https?:\/\/\S+$/i.test(s)) return null;
	let url;
	try {
		url = new URL(s);
	} catch {
		return null;
	}
	return fragmentParam(url.hash, "t");
}
/** Reads a payload: the version, the compressed JSON (at most 40 KB), then each document as a theme file would be. */
async function decodeThemePayload(payload) {
	if (payload.length > 65536) return {
		ok: false,
		code: "too-large"
	};
	const m = PAYLOAD.exec(payload);
	if (!m) return {
		ok: false,
		code: /^\d+\./.test(payload) && !/^1\./.test(payload) ? "version" : "incomplete"
	};
	if (Number(m[1]) !== 1) return {
		ok: false,
		code: "version"
	};
	if (!canCompress()) return {
		ok: false,
		code: "browser"
	};
	const packed = fromBase64url(m[2]);
	if (!packed) return {
		ok: false,
		code: "incomplete"
	};
	let json;
	try {
		json = await collect(streamOf(packed).pipeThrough(deflateRaw("decompress")), MAX_LINK_JSON);
	} catch {
		return {
			ok: false,
			code: "incomplete"
		};
	}
	if (json === "too-large") return {
		ok: false,
		code: "too-large"
	};
	let value;
	try {
		value = JSON.parse(new TextDecoder("utf-8", { fatal: true }).decode(json));
	} catch {
		return {
			ok: false,
			code: "incomplete"
		};
	}
	if (!Array.isArray(value) || value.length < 1 || value.length > 2) return {
		ok: false,
		code: "kinds"
	};
	const docs = [];
	for (let i = 0; i < value.length; i++) {
		if (new TextEncoder().encode(JSON.stringify(value[i])).length > 16384) return {
			ok: false,
			code: "document",
			error: "size",
			path: "",
			index: i
		};
		const r = validateTheme(value[i]);
		if (!r.ok) return {
			ok: false,
			code: "document",
			error: r.error,
			path: r.path,
			index: i
		};
		docs.push(r.doc);
	}
	if (!linkableKinds(docs)) return {
		ok: false,
		code: "kinds"
	};
	return {
		ok: true,
		docs
	};
}
/** Reads a theme link: any http(s) address whose fragment carries `t=`. Null when the text is not a theme link at all. */
async function decodeThemeLink(text) {
	const payload = themePayloadOf(text);
	return payload === null ? null : decodeThemePayload(payload);
}
// ../OpenTodo/web/src/lib/theme/kit.ts
/** The largest theme file read, in bytes (as the app's importer). */
var MAX_THEME_FILE_BYTES = 65536;
/**
* Reads a theme file's text as the app's importer does: at most 64 KB, `//` and
* `/* *\/` comments and trailing commas allowed, the document at most 16 KB, then
* the format's rules and the migration. Codes only (`size`, `json`, then the
* validator's codes with the path of the key).
*/
function readTheme(text) {
	if (new TextEncoder().encode(text).length > 65536) return {
		ok: false,
		error: "size",
		path: ""
	};
	let value;
	try {
		value = JSON.parse(stripJsonc(text.replace(/^﻿/, "")));
	} catch {
		return {
			ok: false,
			error: "json",
			path: ""
		};
	}
	if (new TextEncoder().encode(JSON.stringify(value)).length > 16384) return {
		ok: false,
		error: "size",
		path: ""
	};
	return validateTheme(value);
}
export { CSS_TOKENS, DERIVE_VERSION, GAMUT_TOLERANCE, MAX_LINK_JSON, MAX_LINK_PAYLOAD, MAX_THEME_BYTES, MAX_THEME_FILE_BYTES, THEME_FORMAT, THEME_LINK_VERSION, THEME_TOKENS, checkTheme, cssName, decodeThemeLink, decodeThemePayload, deriveTheme, encodeThemeLink, encodeThemePayload, linkableKinds, migrate, parseTheme, readTheme, themePayloadOf, validateTheme };
