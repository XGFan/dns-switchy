// node_modules/preact/dist/preact.mjs
var e, t, n, r, i, a, o, s, c, l, u = Symbol.for("pv"), d = {}, f = [], p = /^m(i|n|o|s|text|space)$/, m = Array.isArray, h = f.slice, g = Object.assign;
function _(e) {
	e && e.parentNode && e.remove();
}
function v(n, r, i, a, o) {
	var s = {
		type: n,
		props: r,
		key: i,
		ref: a,
		__k: null,
		__: null,
		__b: 0,
		__e: null,
		__c: null,
		constructor: u,
		__v: o || ++t,
		__i: -1,
		__u: 0
	};
	return !o && e.vnode && e.vnode(s), s;
}
function y(e) {
	return e.children;
}
function b(e, t) {
	this.props = e, this.context = t, this.__g = 0;
}
function x(e, t) {
	if (t != null) {
		for (var n; t < e.__k.length; t++) if ((n = e.__k[t]) && n.__e) return n.__e;
		if (typeof e.type != "function" || e.props.__P) return null;
	}
	return e.__ && x(e.__, e.__i + 1);
}
function S(t) {
	(8 & t.__g || (t.__g |= 8, n.push(t), i++)) && r == e.debounceRendering || ((r = e.debounceRendering) || queueMicrotask)(C);
}
function C() {
	try {
		for (var t, o, s, c, l, d, f, p = 1; n.length;) if (e.__k && e.__k(), n.length > p && n.sort(a), t = n.shift(), p = n.length, t && 8 & t.__g && (l = t.__P) && (c = (o = t.__v).__e, d = [], f = [], (s = g({ constructor: u }, o)).__v = o.__v + 1, e.vnode && e.vnode(s), A(l, s, o, t.__n, l.namespaceURI, 32 & o.__u ? [c] : null, d, c || x(o), 32 & o.__u, f), s.__v = o.__v, s.__.__k[s.__i] = s, M(d, s, f), o.__ = o.__e = null, s.__e != c)) for (; (s = s.__) && s.__c && !s.props.__P;) s.__e = null, s.__k.some(function(e) {
			return e && (s.__e = e.__e);
		});
	} finally {
		(i = n.length) && (r || queueMicrotask)(C);
	}
}
function ee(e, t, n, r, i, a, o, s, c, l, u) {
	var p, h, g, _, v, y, b, x = r.__k || f;
	for (m(t) || (t = [t]), c = w(n, t, x, c, y = t.length), p = 0; p < y; p++) (g = n.__k[p]) != null && (h = ~g.__i && x[g.__i] || d, g.__i = p, b = A(e, g, h, i, a, o, s, c, l, u), _ = g.__e, (h.ref != g.ref || 8 & h.__u) && (h.ref && P(h.ref, null, g, h), g.ref && u.push(g.ref, g.__c || _, g)), v ||= _, !(4 & g.__u) || g.__v && c && c == h.__e && typeof g.type == "function" ? typeof g.type == "function" && b !== void 0 ? c = b : _ && (c = _.nextSibling) : c = T(g, c, e, !h.__v), h.__ && (h.__ = h.__e = null), g.__u &= -21);
	return n.__e = v, c;
}
function w(e, t, n, r, i) {
	var a, o, s, c, l, d, f, p, h, g = n.length, _ = g, b = 0, S = 0, C = e.__k = Array(i);
	for (a = 0; a < i; a++) (o = t[a]) != null && typeof o != "boolean" && typeof o != "function" ? (typeof o != "object" || o.constructor === String ? o = C[a] = v(null, o) : m(o) ? o = C[a] = v(y, { children: o }) : o.constructor === u && o.__b ? o = C[a] = v(o.type, o.props, o.key, o.ref, o.__v) : C[a] = o, c = a + b, o.__ = e, o.__b = e.__b + 1, s = null, ~(l = o.__i = E(o, n, c, _)) && (_--, (s = n[l]) && (s.__u |= 2)), s && s.__v ? (o.__u |= 16, l == c - 1 ? b-- : l == c + 1 ? b++ : l != c && (l > c ? b-- : b++, S = 1)) : (~l || (i > g ? b-- : i < g && b++), typeof o.type != "function" && (o.__u |= 4))) : C[a] = null;
	if (S) {
		for (d = [], f = [], a = 0; a < i; a++) if ((o = C[a]) && 16 & o.__u) {
			for (b = 0, p = d.length; b < p;) d[h = b + p >> 1] < o.__i ? b = h + 1 : p = h;
			d[b] = o.__i, f[a] = b + 1;
		}
		for (b = d.length; a--;) f[a] && (f[a] == b ? b-- : C[a].__u |= 4);
	}
	if (_) for (a = 0; a < g; a++) !(s = n[a]) || 2 & s.__u || (s.__e == r && (r = x(s)), F(s, s));
	return r;
}
function T(e, t, n, r) {
	var i, a, o, s, c;
	if (typeof e.type == "function") {
		if (e.props.__P) return t;
		if (i = e.__k) for (a = 0; a < i.length; a++) (o = i[a]) && (o.__ = e, t = T(o, t, n, !1));
		return t;
	}
	for (t && !t.parentNode && (t = x(e)) && !t.parentNode && (t = null), s = e.__e, c = t; c && c.nodeType == 8;) c = c.nextSibling;
	for (s != c && (!r && n.moveBefore && s.parentNode ? n.moveBefore(s, t) : n.insertBefore(s, t || null)), t = s; (t &&= t.nextSibling) && t.nodeType == 8 && !t.data.startsWith("$s"););
	return t;
}
function E(e, t, n, r) {
	var i, a = e.key, o = e.type, s = t[n], c = s && !(2 & s.__u);
	if (s === null && a == null || c && a == s.key && o == s.type) return n;
	if (r > +!!c) {
		for (i = n - 1; i >= 0; i--) if ((s = t[i]) && !(2 & s.__u) && a == s.key && o == s.type) return i;
		for (i = n + 1; i < t.length; i++) if ((s = t[i]) && !(2 & s.__u) && a == s.key && o == s.type) return i;
	}
	return -1;
}
function D(e, t, n) {
	n ??= "", t[0] == "-" ? e.setProperty(t, n) : e[t] = n;
}
function O(e, t, n, r, i) {
	var a, o;
	if (t == "style") {
		if (typeof n == "string") e.style.cssText = n;
		else {
			if (typeof r == "string" && (e.style.cssText = r = ""), r) for (t in r) n && t in n || D(e.style, t);
			if (n) for (t in n) r && n[t] === r[t] || D(e.style, t, n[t]);
		}
	} else if (t[0] == "o" && t[1] == "n") typeof n != "function" && (n = null), (e.__e ||= {})[t] = n, n && typeof r == "function" || (o = l[t] || (l[t] = k(t)), (e.__a ||= {})[t] = c, a = t != (t = t.replace(s, "$1")), (t = t.slice(2))[0] < "a" && (t = t.toLowerCase()), n ? e.addEventListener(t, o, a) : e.removeEventListener(t, o, a));
	else {
		if (i == "http://www.w3.org/2000/svg") t = t.replace(/xlink(H|:h)/, "h").replace(/sName$/, "s");
		else if (t != "width" && t != "height" && t != "href" && t != "list" && t != "form" && t != "tabIndex" && t != "download" && t != "rowSpan" && t != "colSpan" && t != "role" && t != "popover" && t in e) try {
			e[t] = n ?? "";
			return;
		} catch {}
		if (typeof n == "function") return;
		n == null || !1 === n && t[4] != "-" ? e.removeAttribute(t) : e.setAttribute(t, t == "popover" && n == 1 ? "" : n);
	}
}
function k(t) {
	return function(n) {
		var r = this.__e;
		if (r) {
			if (r = r[t], n[o] == null) n[o] = c++;
			else if (n[o] < this.__a[t]) return;
			return r(e.event ? e.event(n) : n);
		}
	};
}
function A(t, n, r, i, a, o, s, c, l, d) {
	var p, m, h, v, S, C, w, T, E, D, O, k, A, M, P, I, L, R, z = n.type;
	if (n.constructor !== u) return null;
	128 & r.__u && (l = 32 & r.__u, p = r.__c.__z) && (n.__u |= l, m = o = [], p.nodeType == 8 ? c = j(p, o) : o.push(p), c = o[0] || c), (p = e.__b) && p(n);
	e: if (typeof z == "function") {
		h = s.length;
		try {
			if (T = n.props, E = (p = z.prototype) && p.render, D = (p = z.contextType) && i[p.__c], O = p ? D ? D.props.value : p.__ : i, (v = r.__c) ? (n.__c = v, 2 & v.__g && (v.__g |= 1)) : (E ? n.__c = v = new z(T, O) : (n.__c = v = new b(T, O), v.constructor = z, v.render = ne), D && D.sub(v), v.state || (v.state = {}), v.__n = i, v.__g |= 8, v.__h = [], v.__k = []), E && (v.__s || (v.__s = v.state), z.getDerivedStateFromProps && (v.__s == v.state && (v.__s = g({}, v.__s)), g(v.__s, z.getDerivedStateFromProps(T, v.__s)))), S = v.props, C = v.state, v.__v = n, r.__c) {
				if (T !== S && E && !z.getDerivedStateFromProps && v.componentWillReceiveProps && v.componentWillReceiveProps(T, O), n.__v == r.__v && !(8 & v.__g) || !(4 & v.__g) && v.shouldComponentUpdate && !1 === v.shouldComponentUpdate(T, v.__s, O)) {
					n.__v != r.__v && (v.props = T, v.state = v.__s, v.__g &= -9), n.__e = r.__e, n.__k = r.__k, n.__k.some(function(e) {
						e && (e.__ = n);
					}), f.push.apply(v.__h, v.__k), v.__k = [], v.__h.length && s.push(v), c = x(r);
					break e;
				}
				v.componentWillUpdate && v.componentWillUpdate(T, v.__s, O), E && v.componentDidUpdate && v.__h.push(function() {
					v.componentDidUpdate(S, C, w);
				});
			} else E && !z.getDerivedStateFromProps && v.componentWillMount && v.componentWillMount(), E && v.componentDidMount && v.__h.push(v.componentDidMount);
			v.context = O, v.props = T, v.__P = t, v.__g &= -5, k = e.__r, A = E ? 1 : 25;
			do
				v.__g &= -9, k && k(n), p = v.render(v.props, v.state = v.__s, v.context);
			while (8 & v.__g && --A);
			E && (f.push.apply(v.__h, v.__k), v.__k = []), v.state = v.__s, v.getChildContext && (i = g({}, i, v.getChildContext())), E && r.__c && v.getSnapshotBeforeUpdate && (w = v.getSnapshotBeforeUpdate(S, C)), M = p && p.type === y && p.key == null ? p.props.children : p, T.__P && (p = c, a = (t = T.__P).namespaceURI, l = o = null, r.props && r.props.__P != t && (r.__k.some(function(e) {
				e && F(e, e);
			}), r.__k = null), c = r.__k && x(r, 0)), c = ee(t, M, n, r, i, a, o, s, c, l, d), T.__P && (n.__e = null, c = p), n.__u &= -161, m && m.some(_), v.__h.length && s.push(v), 1 & v.__g && (v.__g &= -4);
		} catch (t) {
			if (s.length = h, n.__v = null, l || o) {
				if (t && t.then) {
					if (n.__u |= 128 | l, o) {
						for (~(L = o.indexOf(c || void 0)) || (L = o.length); (R = o[L - 1]) && R.nodeType == 8;) L--;
						for (; L < o.length; L++) if (R = o[L]) {
							if (o[L] = null, P) {
								if (R == I) break;
							} else {
								if (R.nodeType != 8) break;
								R.data.startsWith("$s") && (I = j(P = R));
							}
						}
					}
					if (!P) {
						for (; c && c.nodeType == 8 && c.nextSibling;) c = c.nextSibling;
						P = c;
					}
					(p = j(P = n.__c.__z || (n.__c.__z = P))) ? (n.__e = P, c = p) : n.__e = c, c &&= c.nextSibling;
				} else o && o.some(_);
			} else n.__e = r.__e;
			n.__k ||= r.__k || [], n.__k.some(function(e) {
				e && (e.__ = n);
			}), t && t.then || te(n), (p = r.__c) && p.__v != n && ((n.__c = p).__v = n), e.__e(t, n, r);
		}
	} else c = n.__e = N(r.__e, n, r, i, a, o, s, l, d, t);
	return (p = e.diffed) && p(n), c;
}
function j(e, t) {
	if (e && e.nodeType == 8 && e.data.startsWith("$s")) for (var n = 1; e = e.nextSibling;) {
		if (e.nodeType == 8) {
			if (e.data.startsWith("$s")) n++;
			else if (e.data.startsWith("/$s") && !--n) return e;
		}
		t && t.push(e);
	}
}
function te(e) {
	e && (e.__c && (e.__c.__g |= 4), e.__k && e.__k.some(te));
}
function M(t, n, r) {
	for (var i = 0; i < r.length;) P(r[i++], r[i++], r[i++]);
	e.__c && e.__c(n, t), t.some(function(n) {
		try {
			t = n.__h, n.__h = [], t.some(function(e) {
				e.call(n);
			});
		} catch (t) {
			e.__e(t, n.__v);
		}
	});
}
function N(t, n, r, i, a, o, s, c, l, u) {
	var f, m, g, v, y, b, S, C, w = r.props || d, T = n.props, E = n.type;
	if (E == "svg" ? a = "http://www.w3.org/2000/svg" : E == "math" ? a = "http://www.w3.org/1998/Math/MathML" : a ||= "http://www.w3.org/1999/xhtml", o) {
		for (f = 0; f < o.length; f++) if ((y = o[f]) && (E ? y.localName == E : y.nodeType == 3)) {
			t = y, o[f] = null;
			break;
		}
	}
	if (!t) {
		if (C = u.ownerDocument || document, !E) return C.createTextNode(T);
		t = C.createElementNS(a, E, T.is ? T : u), c &&= (e.__m && e.__m(n, o), !1), o = null;
	}
	if (E) {
		if (u = E == "template" && t.content || t, o = E == "textarea" && T.defaultValue != null ? null : o && h.call(u.childNodes), !c && o) for (w = {}, f = 0; f < t.attributes.length; f++) w[(y = t.attributes[f]).name] = y.value;
		for (f in w) y = w[f], f == "dangerouslySetInnerHTML" ? g = y : f == "children" || f in T || f == "value" && "defaultValue" in T || f == "checked" && "defaultChecked" in T || O(t, f, null, y, a);
		for (f in T) y = T[f], f == "children" ? v = y : f == "dangerouslySetInnerHTML" ? m = y : f == "value" ? b = y : f == "checked" ? S = y : c && typeof y != "function" || w[f] === y || O(t, f, y, w[f], a);
		m ? (c || g && (m.__html == g.__html || m.__html == t.innerHTML) || (t.innerHTML = m.__html), n.__k = []) : (g && (t.textContent = ""), (E == "foreignObject" || a == "http://www.w3.org/1998/Math/MathML" && p.test(E)) && (a = "http://www.w3.org/1999/xhtml"), ee(u, v, n, r, i, a, o, s, o ? o[0] : r.__k && x(r, 0), c, l), o && o.some(_)), c && E != "textarea" || (f = "value", E == "progress" && b == null ? t.removeAttribute(f) : b == null || b === t[f] && (E != "progress" || b) || O(t, f, b, w[f], a), f = "checked", S != null && S != t[f] && O(t, f, S, w[f], a));
	} else w === T || c && t.data == T || (t.data = T);
	return t;
}
function P(t, n, r, i) {
	try {
		typeof t == "function" ? n ? n.__x = t(n) || 1 : (i &&= i.__c || i.__e) && (n = i.__x) && (i.__x = null, typeof n == "function" ? n() : t(null)) : t.current = n;
	} catch (t) {
		e.__e(t, r);
	}
}
function F(t, n, r) {
	var i, a, o, s;
	if (e.unmount && e.unmount(t), !(i = t.ref) || i.current && i.current != t.__e || P(i, null, n, t), i = t.__c) {
		if (i.componentWillUnmount) try {
			i.componentWillUnmount();
		} catch (t) {
			e.__e(t, n);
		}
		i.__P = i.__n = null;
	}
	if (i = t.__k) for (s = 0; s < i.length; s++) i[s] && F(i[s], n, typeof t.type != "function" || r && !t.props.__P);
	r || ((i = t.__c) && (i = i.__z) && (a = j(i, o = [])) && (i == t.__e && o.some(_), _(a), _(i)), _(t.__e)), t.__e = t.__c = t.__ = null;
}
function ne(e, t, n) {
	return this.constructor(e, n);
}
function I(t, n) {
	var r, i, a, o;
	e.__ && e.__(t, n), n.nodeType == 9 && (n = n.documentElement), i = (r = t && 32 & t.__u) ? null : n.__k, n.__k = v(y, { children: [t] }), a = [], o = [], A(n, n.__k, i || d, d, n.namespaceURI, i ? null : n.firstChild ? h.call(n.childNodes) : null, a, i ? i.__e : n.firstChild, r, o), M(a, n.__k, o), n.__k.props.children = null;
}
e = { __e: function(e, t, n, r) {
	for (var a, o, s; t = t.__;) if ((a = t.__c) && (t = a.__v) && !(1 & a.__g)) {
		a.__g |= 4;
		try {
			if ((s = (o = a.constructor) && o.getDerivedStateFromError) && a.setState(o.getDerivedStateFromError(e)), a.componentDidCatch && (a.componentDidCatch(e, r || {}), s = 1), s && 8 & a.__g) return void (a.__g |= 2);
		} catch (t) {
			e = t;
		}
	}
	throw i = 0, e;
} }, t = 0, b.prototype.setState = function(e, t) {
	var n = this.__s;
	n && n != this.state || (n = this.__s = g({}, this.state)), typeof e == "function" && (e = e(g({}, n), this.props)), e && (g(n, e), this.__v && (t && this.__k.push(t), S(this)));
}, b.prototype.forceUpdate = function(e) {
	this.__v && (this.__g |= 4, e && this.__h.push(e), S(this));
}, b.prototype.render = y, n = [], i = 0, a = function(e, t) {
	return e.__v.__b - t.__v.__b;
}, o = Symbol(), s = /(PointerCapture)$|Capture$/i, c = 0, l = {};
// src/panel-bundle.css?inline
var L = "@layer pico{:host,:root{--pico-font-family-emoji:\"Apple Color Emoji\",\"Segoe UI Emoji\",\"Segoe UI Symbol\",\"Noto Color Emoji\";--pico-font-family-sans-serif:system-ui,\"Segoe UI\",Roboto,Oxygen,Ubuntu,Cantarell,Helvetica,Arial,\"Helvetica Neue\",sans-serif,var(--pico-font-family-emoji);--pico-font-family-monospace:ui-monospace,SFMono-Regular,\"SF Mono\",Menlo,Consolas,\"Liberation Mono\",monospace,var(--pico-font-family-emoji);--pico-font-family:var(--pico-font-family-sans-serif);--pico-line-height:1.5;--pico-font-weight:400;--pico-font-size:100%;--pico-text-underline-offset:.1rem;--pico-border-radius:.25rem;--pico-border-width:.0625rem;--pico-outline-width:.125rem;--pico-transition:.2s ease-in-out;--pico-spacing:1rem;--pico-typography-spacing-vertical:1rem;--pico-block-spacing-vertical:var(--pico-spacing);--pico-block-spacing-horizontal:var(--pico-spacing);--pico-grid-column-gap:var(--pico-spacing);--pico-grid-row-gap:var(--pico-spacing);--pico-form-element-spacing-vertical:.75rem;--pico-form-element-spacing-horizontal:1rem;--pico-group-box-shadow:0 0 0 #0000;--pico-group-box-shadow-focus-with-button:0 0 0 var(--pico-outline-width) var(--pico-primary-focus);--pico-group-box-shadow-focus-with-input:0 0 0 .0625rem var(--pico-form-element-border-color);--pico-modal-overlay-backdrop-filter:blur(.375rem);--pico-nav-element-spacing-vertical:1rem;--pico-nav-element-spacing-horizontal:.5rem;--pico-nav-link-spacing-vertical:.5rem;--pico-nav-link-spacing-horizontal:.5rem;--pico-nav-breadcrumb-divider:\">\";--pico-icon-checkbox:url(\"data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='24' height='24' viewBox='0 0 24 24' fill='none' stroke='rgb(255, 255, 255)' stroke-width='4' stroke-linecap='round' stroke-linejoin='round'%3E%3Cpolyline points='20 6 9 17 4 12'%3E%3C/polyline%3E%3C/svg%3E\");--pico-icon-minus:url(\"data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='24' height='24' viewBox='0 0 24 24' fill='none' stroke='rgb(255, 255, 255)' stroke-width='4' stroke-linecap='round' stroke-linejoin='round'%3E%3Cline x1='5' y1='12' x2='19' y2='12'%3E%3C/line%3E%3C/svg%3E\");--pico-icon-chevron:url(\"data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='24' height='24' viewBox='0 0 24 24' fill='none' stroke='rgb(136, 145, 164)' stroke-width='2' stroke-linecap='round' stroke-linejoin='round'%3E%3Cpolyline points='6 9 12 15 18 9'%3E%3C/polyline%3E%3C/svg%3E\");--pico-icon-date:url(\"data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='24' height='24' viewBox='0 0 24 24' fill='none' stroke='rgb(136, 145, 164)' stroke-width='2' stroke-linecap='round' stroke-linejoin='round'%3E%3Crect x='3' y='4' width='18' height='18' rx='2' ry='2'%3E%3C/rect%3E%3Cline x1='16' y1='2' x2='16' y2='6'%3E%3C/line%3E%3Cline x1='8' y1='2' x2='8' y2='6'%3E%3C/line%3E%3Cline x1='3' y1='10' x2='21' y2='10'%3E%3C/line%3E%3C/svg%3E\");--pico-icon-time:url(\"data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='24' height='24' viewBox='0 0 24 24' fill='none' stroke='rgb(136, 145, 164)' stroke-width='2' stroke-linecap='round' stroke-linejoin='round'%3E%3Ccircle cx='12' cy='12' r='10'%3E%3C/circle%3E%3Cpolyline points='12 6 12 12 16 14'%3E%3C/polyline%3E%3C/svg%3E\");--pico-icon-search:url(\"data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='24' height='24' viewBox='0 0 24 24' fill='none' stroke='rgb(136, 145, 164)' stroke-width='1.5' stroke-linecap='round' stroke-linejoin='round'%3E%3Ccircle cx='11' cy='11' r='8'%3E%3C/circle%3E%3Cline x1='21' y1='21' x2='16.65' y2='16.65'%3E%3C/line%3E%3C/svg%3E\");--pico-icon-close:url(\"data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='24' height='24' viewBox='0 0 24 24' fill='none' stroke='rgb(136, 145, 164)' stroke-width='3' stroke-linecap='round' stroke-linejoin='round'%3E%3Cline x1='18' y1='6' x2='6' y2='18'%3E%3C/line%3E%3Cline x1='6' y1='6' x2='18' y2='18'%3E%3C/line%3E%3C/svg%3E\");--pico-icon-loading:url(\"data:image/svg+xml,%3Csvg fill='none' height='24' width='24' viewBox='0 0 24 24' xmlns='http://www.w3.org/2000/svg' %3E%3Cstyle%3E g %7B animation: rotate 2s linear infinite; transform-origin: center center; %7D circle %7B stroke-dasharray: 75,100; stroke-dashoffset: -5; animation: dash 1.5s ease-in-out infinite; stroke-linecap: round; %7D @keyframes rotate %7B 0%25 %7B transform: rotate(0deg); %7D 100%25 %7B transform: rotate(360deg); %7D %7D @keyframes dash %7B 0%25 %7B stroke-dasharray: 1,100; stroke-dashoffset: 0; %7D 50%25 %7B stroke-dasharray: 44.5,100; stroke-dashoffset: -17.5; %7D 100%25 %7B stroke-dasharray: 44.5,100; stroke-dashoffset: -62; %7D %7D %3C/style%3E%3Cg%3E%3Ccircle cx='12' cy='12' r='10' fill='none' stroke='rgb(136, 145, 164)' stroke-width='4' /%3E%3C/g%3E%3C/svg%3E\")}@media (width>=576px){:host,:root{--pico-font-size:106.25%}}@media (width>=768px){:host,:root{--pico-font-size:112.5%}}@media (width>=1024px){:host,:root{--pico-font-size:118.75%}}@media (width>=1280px){:host,:root{--pico-font-size:125%}}@media (width>=1536px){:host,:root{--pico-font-size:131.25%}}a,a.contrast,a.secondary{--pico-text-decoration:underline}small{--pico-font-size:.875em}h1,h2,h3,h4,h5,h6{--pico-font-weight:700}h1{--pico-font-size:2rem;--pico-line-height:1.125;--pico-typography-spacing-top:3rem}h2{--pico-font-size:1.75rem;--pico-line-height:1.15;--pico-typography-spacing-top:2.625rem}h3{--pico-font-size:1.5rem;--pico-line-height:1.175;--pico-typography-spacing-top:2.25rem}h4{--pico-font-size:1.25rem;--pico-line-height:1.2;--pico-typography-spacing-top:1.874rem}h5{--pico-font-size:1.125rem;--pico-line-height:1.225;--pico-typography-spacing-top:1.6875rem}h6{--pico-font-size:1rem;--pico-line-height:1.25;--pico-typography-spacing-top:1.5rem}tfoot td,tfoot th,thead td,thead th{--pico-font-weight:600;--pico-border-width:.1875rem}code,kbd,pre,samp{--pico-font-family:var(--pico-font-family-monospace)}kbd{--pico-font-weight:bolder}:where(select,textarea),input:not([type=submit],[type=button],[type=reset],[type=checkbox],[type=radio],[type=file]){--pico-outline-width:.0625rem}[type=search]{--pico-border-radius:5rem}[type=checkbox],[type=radio]{--pico-border-width:.125rem}[type=checkbox][role=switch]{--pico-border-width:.1875rem}details.dropdown summary:not([role=button]){--pico-outline-width:.0625rem}nav details.dropdown summary:focus-visible{--pico-outline-width:.125rem}[role=search]{--pico-border-radius:5rem}[role=group]:has(button.secondary:focus,[type=submit].secondary:focus,[type=button].secondary:focus,[role=button].secondary:focus),[role=search]:has(button.secondary:focus,[type=submit].secondary:focus,[type=button].secondary:focus,[role=button].secondary:focus){--pico-group-box-shadow-focus-with-button:0 0 0 var(--pico-outline-width) var(--pico-secondary-focus)}[role=group]:has(button.contrast:focus,[type=submit].contrast:focus,[type=button].contrast:focus,[role=button].contrast:focus),[role=search]:has(button.contrast:focus,[type=submit].contrast:focus,[type=button].contrast:focus,[role=button].contrast:focus){--pico-group-box-shadow-focus-with-button:0 0 0 var(--pico-outline-width) var(--pico-contrast-focus)}[role=group] [role=button],[role=group] [type=button],[role=group] [type=submit],[role=group] button,[role=search] [role=button],[role=search] [type=button],[role=search] [type=submit],[role=search] button{--pico-form-element-spacing-horizontal:2rem}.pico details summary[role=button]:not(.outline):after,.pico [aria-busy=true]:not(input,select,textarea):is(button,[type=submit],[type=button],[type=reset],[role=button]):not(.outline):before{filter:brightness(0)invert()}:host(:not([data-theme=dark])),:root:not([data-theme=dark]),[data-theme=light]{color-scheme:light;--pico-background-color:#fff;--pico-color:#373c44;--pico-text-selection-color:#029ae840;--pico-muted-color:#646b79;--pico-muted-border-color:#e7eaf0;--pico-primary:#0172ad;--pico-primary-background:#0172ad;--pico-primary-border:var(--pico-primary-background);--pico-primary-underline:#0172ad80;--pico-primary-hover:#015887;--pico-primary-hover-background:#02659a;--pico-primary-hover-border:var(--pico-primary-hover-background);--pico-primary-hover-underline:var(--pico-primary-hover);--pico-primary-focus:#029ae880;--pico-primary-inverse:#fff;--pico-secondary:#5d6b89;--pico-secondary-background:#525f7a;--pico-secondary-border:var(--pico-secondary-background);--pico-secondary-underline:#5d6b8980;--pico-secondary-hover:#48536b;--pico-secondary-hover-background:#48536b;--pico-secondary-hover-border:var(--pico-secondary-hover-background);--pico-secondary-hover-underline:var(--pico-secondary-hover);--pico-secondary-focus:#5d6b8940;--pico-secondary-inverse:#fff;--pico-contrast:#181c25;--pico-contrast-background:#181c25;--pico-contrast-border:var(--pico-contrast-background);--pico-contrast-underline:#181c2580;--pico-contrast-hover:#000;--pico-contrast-hover-background:#000;--pico-contrast-hover-border:var(--pico-contrast-hover-background);--pico-contrast-hover-underline:var(--pico-secondary-hover);--pico-contrast-focus:#5d6b8940;--pico-contrast-inverse:#fff;--pico-box-shadow:.0145rem .029rem .174rem #8191b504,.0335rem .067rem .402rem #8191b506,.0625rem .125rem .75rem #8191b508,.1125rem .225rem 1.35rem #8191b509,.2085rem .417rem 2.502rem #8191b50b,.5rem 1rem 6rem #8191b50f,0 0 0 .0625rem #8191b504;--pico-h1-color:#2d3138;--pico-h2-color:#373c44;--pico-h3-color:#424751;--pico-h4-color:#4d535e;--pico-h5-color:#5c6370;--pico-h6-color:#646b79;--pico-mark-background-color:#fde7c0;--pico-mark-color:#0f1114;--pico-ins-color:#1d6a54;--pico-del-color:#883935;--pico-blockquote-border-color:var(--pico-muted-border-color);--pico-blockquote-footer-color:var(--pico-muted-color);--pico-button-box-shadow:0 0 0 #0000;--pico-button-hover-box-shadow:0 0 0 #0000;--pico-table-border-color:var(--pico-muted-border-color);--pico-table-row-stripped-background-color:#6f78870a;--pico-code-background-color:#f3f5f7;--pico-code-color:#646b79;--pico-code-kbd-background-color:var(--pico-color);--pico-code-kbd-color:var(--pico-background-color);--pico-form-element-background-color:#fbfcfc;--pico-form-element-selected-background-color:#dfe3eb;--pico-form-element-border-color:#cfd5e2;--pico-form-element-color:#23262c;--pico-form-element-placeholder-color:var(--pico-muted-color);--pico-form-element-active-background-color:#fff;--pico-form-element-active-border-color:var(--pico-primary-border);--pico-form-element-focus-color:var(--pico-primary-border);--pico-form-element-disabled-opacity:.5;--pico-form-element-invalid-border-color:#b86a6b;--pico-form-element-invalid-active-border-color:#c84f48;--pico-form-element-invalid-focus-color:var(--pico-form-element-invalid-active-border-color);--pico-form-element-valid-border-color:#4c9b8a;--pico-form-element-valid-active-border-color:#279977;--pico-form-element-valid-focus-color:var(--pico-form-element-valid-active-border-color);--pico-switch-background-color:#bfc7d9;--pico-switch-checked-background-color:var(--pico-primary-background);--pico-switch-color:#fff;--pico-switch-thumb-box-shadow:0 0 0 #0000;--pico-range-border-color:#dfe3eb;--pico-range-active-border-color:#bfc7d9;--pico-range-thumb-border-color:var(--pico-background-color);--pico-range-thumb-color:var(--pico-secondary-background);--pico-range-thumb-active-color:var(--pico-primary-background);--pico-accordion-border-color:var(--pico-muted-border-color);--pico-accordion-active-summary-color:var(--pico-primary-hover);--pico-accordion-close-summary-color:var(--pico-color);--pico-accordion-open-summary-color:var(--pico-muted-color);--pico-card-background-color:var(--pico-background-color);--pico-card-border-color:var(--pico-muted-border-color);--pico-card-box-shadow:var(--pico-box-shadow);--pico-card-sectioning-background-color:#fbfcfc;--pico-dropdown-background-color:#fff;--pico-dropdown-border-color:#eff1f4;--pico-dropdown-box-shadow:var(--pico-box-shadow);--pico-dropdown-color:var(--pico-color);--pico-dropdown-hover-background-color:#eff1f4;--pico-loading-spinner-opacity:.5;--pico-modal-overlay-background-color:#e8eaedbf;--pico-progress-background-color:#dfe3eb;--pico-progress-color:var(--pico-primary-background);--pico-tooltip-background-color:var(--pico-contrast-background);--pico-tooltip-color:var(--pico-contrast-inverse);--pico-icon-valid:url(\"data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='24' height='24' viewBox='0 0 24 24' fill='none' stroke='rgb(76, 154.5, 137.5)' stroke-width='2' stroke-linecap='round' stroke-linejoin='round'%3E%3Cpolyline points='20 6 9 17 4 12'%3E%3C/polyline%3E%3C/svg%3E\");--pico-icon-invalid:url(\"data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='24' height='24' viewBox='0 0 24 24' fill='none' stroke='rgb(200.25, 79.25, 72.25)' stroke-width='2' stroke-linecap='round' stroke-linejoin='round'%3E%3Ccircle cx='12' cy='12' r='10'%3E%3C/circle%3E%3Cline x1='12' y1='8' x2='12' y2='12'%3E%3C/line%3E%3Cline x1='12' y1='16' x2='12.01' y2='16'%3E%3C/line%3E%3C/svg%3E\")}:host(:not([data-theme=dark])) input:is([type=submit],[type=button],[type=reset],[type=checkbox],[type=radio],[type=file]),:root:not([data-theme=dark]) input:is([type=submit],[type=button],[type=reset],[type=checkbox],[type=radio],[type=file]),[data-theme=light] input:is([type=submit],[type=button],[type=reset],[type=checkbox],[type=radio],[type=file]){--pico-form-element-focus-color:var(--pico-primary-focus)}@media only screen and (prefers-color-scheme:dark){:host(:not([data-theme])),:root:not([data-theme]){color-scheme:dark;--pico-background-color:#13171f;--pico-color:#c2c7d0;--pico-text-selection-color:#01aaff30;--pico-muted-color:#7b8495;--pico-muted-border-color:#202632;--pico-primary:#01aaff;--pico-primary-background:#0172ad;--pico-primary-border:var(--pico-primary-background);--pico-primary-underline:#01aaff80;--pico-primary-hover:#79c0ff;--pico-primary-hover-background:#017fc0;--pico-primary-hover-border:var(--pico-primary-hover-background);--pico-primary-hover-underline:var(--pico-primary-hover);--pico-primary-focus:#01aaff60;--pico-primary-inverse:#fff;--pico-secondary:#969eaf;--pico-secondary-background:#525f7a;--pico-secondary-border:var(--pico-secondary-background);--pico-secondary-underline:#969eaf80;--pico-secondary-hover:#b3b9c5;--pico-secondary-hover-background:#5d6b89;--pico-secondary-hover-border:var(--pico-secondary-hover-background);--pico-secondary-hover-underline:var(--pico-secondary-hover);--pico-secondary-focus:#909ebe40;--pico-secondary-inverse:#fff;--pico-contrast:#dfe3eb;--pico-contrast-background:#eff1f4;--pico-contrast-border:var(--pico-contrast-background);--pico-contrast-underline:#dfe3eb80;--pico-contrast-hover:#fff;--pico-contrast-hover-background:#fff;--pico-contrast-hover-border:var(--pico-contrast-hover-background);--pico-contrast-hover-underline:var(--pico-contrast-hover);--pico-contrast-focus:#cfd5e240;--pico-contrast-inverse:#000;--pico-box-shadow:.0145rem .029rem .174rem #07090c04,.0335rem .067rem .402rem #07090c06,.0625rem .125rem .75rem #07090c08,.1125rem .225rem 1.35rem #07090c09,.2085rem .417rem 2.502rem #07090c0b,.5rem 1rem 6rem #07090c0f,0 0 0 .0625rem #07090c04;--pico-h1-color:#f0f1f3;--pico-h2-color:#e0e3e7;--pico-h3-color:#c2c7d0;--pico-h4-color:#b3b9c5;--pico-h5-color:#a4acba;--pico-h6-color:#8891a4;--pico-mark-background-color:#014063;--pico-mark-color:#fff;--pico-ins-color:#62af9a;--pico-del-color:#ce7e7b;--pico-blockquote-border-color:var(--pico-muted-border-color);--pico-blockquote-footer-color:var(--pico-muted-color);--pico-button-box-shadow:0 0 0 #0000;--pico-button-hover-box-shadow:0 0 0 #0000;--pico-table-border-color:var(--pico-muted-border-color);--pico-table-row-stripped-background-color:#6f78870a;--pico-code-background-color:#1a1f28;--pico-code-color:#8891a4;--pico-code-kbd-background-color:var(--pico-color);--pico-code-kbd-color:var(--pico-background-color);--pico-form-element-background-color:#1c212c;--pico-form-element-selected-background-color:#2a3140;--pico-form-element-border-color:#2a3140;--pico-form-element-color:#e0e3e7;--pico-form-element-placeholder-color:#8891a4;--pico-form-element-active-background-color:#1a1f28;--pico-form-element-active-border-color:var(--pico-primary-border);--pico-form-element-focus-color:var(--pico-primary-border);--pico-form-element-disabled-opacity:.5;--pico-form-element-invalid-border-color:#964a50;--pico-form-element-invalid-active-border-color:#b7403b;--pico-form-element-invalid-focus-color:var(--pico-form-element-invalid-active-border-color);--pico-form-element-valid-border-color:#2a7b6f;--pico-form-element-valid-active-border-color:#16896a;--pico-form-element-valid-focus-color:var(--pico-form-element-valid-active-border-color);--pico-switch-background-color:#333c4e;--pico-switch-checked-background-color:var(--pico-primary-background);--pico-switch-color:#fff;--pico-switch-thumb-box-shadow:0 0 0 #0000;--pico-range-border-color:#202632;--pico-range-active-border-color:#2a3140;--pico-range-thumb-border-color:var(--pico-background-color);--pico-range-thumb-color:var(--pico-secondary-background);--pico-range-thumb-active-color:var(--pico-primary-background);--pico-accordion-border-color:var(--pico-muted-border-color);--pico-accordion-active-summary-color:var(--pico-primary-hover);--pico-accordion-close-summary-color:var(--pico-color);--pico-accordion-open-summary-color:var(--pico-muted-color);--pico-card-background-color:#181c25;--pico-card-border-color:var(--pico-card-background-color);--pico-card-box-shadow:var(--pico-box-shadow);--pico-card-sectioning-background-color:#1a1f28;--pico-dropdown-background-color:#181c25;--pico-dropdown-border-color:#202632;--pico-dropdown-box-shadow:var(--pico-box-shadow);--pico-dropdown-color:var(--pico-color);--pico-dropdown-hover-background-color:#202632;--pico-loading-spinner-opacity:.5;--pico-modal-overlay-background-color:#08090abf;--pico-progress-background-color:#202632;--pico-progress-color:var(--pico-primary-background);--pico-tooltip-background-color:var(--pico-contrast-background);--pico-tooltip-color:var(--pico-contrast-inverse);--pico-icon-valid:url(\"data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='24' height='24' viewBox='0 0 24 24' fill='none' stroke='rgb(42, 123, 111)' stroke-width='2' stroke-linecap='round' stroke-linejoin='round'%3E%3Cpolyline points='20 6 9 17 4 12'%3E%3C/polyline%3E%3C/svg%3E\");--pico-icon-invalid:url(\"data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='24' height='24' viewBox='0 0 24 24' fill='none' stroke='rgb(149.5, 74, 80)' stroke-width='2' stroke-linecap='round' stroke-linejoin='round'%3E%3Ccircle cx='12' cy='12' r='10'%3E%3C/circle%3E%3Cline x1='12' y1='8' x2='12' y2='12'%3E%3C/line%3E%3Cline x1='12' y1='16' x2='12.01' y2='16'%3E%3C/line%3E%3C/svg%3E\")}:host(:not([data-theme])) input:is([type=submit],[type=button],[type=reset],[type=checkbox],[type=radio],[type=file]),:root:not([data-theme]) input:is([type=submit],[type=button],[type=reset],[type=checkbox],[type=radio],[type=file]){--pico-form-element-focus-color:var(--pico-primary-focus)}:host(:not([data-theme])) .pico details summary[role=button].contrast:not(.outline):after,:root:not([data-theme]) .pico details summary[role=button].contrast:not(.outline):after,:host(:not([data-theme])) .pico [aria-busy=true]:not(input,select,textarea).contrast:is(button,[type=submit],[type=button],[type=reset],[role=button]):not(.outline):before,:root:not([data-theme]) .pico [aria-busy=true]:not(input,select,textarea).contrast:is(button,[type=submit],[type=button],[type=reset],[role=button]):not(.outline):before{filter:brightness(0)}}[data-theme=dark]{color-scheme:dark;--pico-background-color:#13171f;--pico-color:#c2c7d0;--pico-text-selection-color:#01aaff30;--pico-muted-color:#7b8495;--pico-muted-border-color:#202632;--pico-primary:#01aaff;--pico-primary-background:#0172ad;--pico-primary-border:var(--pico-primary-background);--pico-primary-underline:#01aaff80;--pico-primary-hover:#79c0ff;--pico-primary-hover-background:#017fc0;--pico-primary-hover-border:var(--pico-primary-hover-background);--pico-primary-hover-underline:var(--pico-primary-hover);--pico-primary-focus:#01aaff60;--pico-primary-inverse:#fff;--pico-secondary:#969eaf;--pico-secondary-background:#525f7a;--pico-secondary-border:var(--pico-secondary-background);--pico-secondary-underline:#969eaf80;--pico-secondary-hover:#b3b9c5;--pico-secondary-hover-background:#5d6b89;--pico-secondary-hover-border:var(--pico-secondary-hover-background);--pico-secondary-hover-underline:var(--pico-secondary-hover);--pico-secondary-focus:#909ebe40;--pico-secondary-inverse:#fff;--pico-contrast:#dfe3eb;--pico-contrast-background:#eff1f4;--pico-contrast-border:var(--pico-contrast-background);--pico-contrast-underline:#dfe3eb80;--pico-contrast-hover:#fff;--pico-contrast-hover-background:#fff;--pico-contrast-hover-border:var(--pico-contrast-hover-background);--pico-contrast-hover-underline:var(--pico-contrast-hover);--pico-contrast-focus:#cfd5e240;--pico-contrast-inverse:#000;--pico-box-shadow:.0145rem .029rem .174rem #07090c04,.0335rem .067rem .402rem #07090c06,.0625rem .125rem .75rem #07090c08,.1125rem .225rem 1.35rem #07090c09,.2085rem .417rem 2.502rem #07090c0b,.5rem 1rem 6rem #07090c0f,0 0 0 .0625rem #07090c04;--pico-h1-color:#f0f1f3;--pico-h2-color:#e0e3e7;--pico-h3-color:#c2c7d0;--pico-h4-color:#b3b9c5;--pico-h5-color:#a4acba;--pico-h6-color:#8891a4;--pico-mark-background-color:#014063;--pico-mark-color:#fff;--pico-ins-color:#62af9a;--pico-del-color:#ce7e7b;--pico-blockquote-border-color:var(--pico-muted-border-color);--pico-blockquote-footer-color:var(--pico-muted-color);--pico-button-box-shadow:0 0 0 #0000;--pico-button-hover-box-shadow:0 0 0 #0000;--pico-table-border-color:var(--pico-muted-border-color);--pico-table-row-stripped-background-color:#6f78870a;--pico-code-background-color:#1a1f28;--pico-code-color:#8891a4;--pico-code-kbd-background-color:var(--pico-color);--pico-code-kbd-color:var(--pico-background-color);--pico-form-element-background-color:#1c212c;--pico-form-element-selected-background-color:#2a3140;--pico-form-element-border-color:#2a3140;--pico-form-element-color:#e0e3e7;--pico-form-element-placeholder-color:#8891a4;--pico-form-element-active-background-color:#1a1f28;--pico-form-element-active-border-color:var(--pico-primary-border);--pico-form-element-focus-color:var(--pico-primary-border);--pico-form-element-disabled-opacity:.5;--pico-form-element-invalid-border-color:#964a50;--pico-form-element-invalid-active-border-color:#b7403b;--pico-form-element-invalid-focus-color:var(--pico-form-element-invalid-active-border-color);--pico-form-element-valid-border-color:#2a7b6f;--pico-form-element-valid-active-border-color:#16896a;--pico-form-element-valid-focus-color:var(--pico-form-element-valid-active-border-color);--pico-switch-background-color:#333c4e;--pico-switch-checked-background-color:var(--pico-primary-background);--pico-switch-color:#fff;--pico-switch-thumb-box-shadow:0 0 0 #0000;--pico-range-border-color:#202632;--pico-range-active-border-color:#2a3140;--pico-range-thumb-border-color:var(--pico-background-color);--pico-range-thumb-color:var(--pico-secondary-background);--pico-range-thumb-active-color:var(--pico-primary-background);--pico-accordion-border-color:var(--pico-muted-border-color);--pico-accordion-active-summary-color:var(--pico-primary-hover);--pico-accordion-close-summary-color:var(--pico-color);--pico-accordion-open-summary-color:var(--pico-muted-color);--pico-card-background-color:#181c25;--pico-card-border-color:var(--pico-card-background-color);--pico-card-box-shadow:var(--pico-box-shadow);--pico-card-sectioning-background-color:#1a1f28;--pico-dropdown-background-color:#181c25;--pico-dropdown-border-color:#202632;--pico-dropdown-box-shadow:var(--pico-box-shadow);--pico-dropdown-color:var(--pico-color);--pico-dropdown-hover-background-color:#202632;--pico-loading-spinner-opacity:.5;--pico-modal-overlay-background-color:#08090abf;--pico-progress-background-color:#202632;--pico-progress-color:var(--pico-primary-background);--pico-tooltip-background-color:var(--pico-contrast-background);--pico-tooltip-color:var(--pico-contrast-inverse);--pico-icon-valid:url(\"data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='24' height='24' viewBox='0 0 24 24' fill='none' stroke='rgb(42, 123, 111)' stroke-width='2' stroke-linecap='round' stroke-linejoin='round'%3E%3Cpolyline points='20 6 9 17 4 12'%3E%3C/polyline%3E%3C/svg%3E\");--pico-icon-invalid:url(\"data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='24' height='24' viewBox='0 0 24 24' fill='none' stroke='rgb(149.5, 74, 80)' stroke-width='2' stroke-linecap='round' stroke-linejoin='round'%3E%3Ccircle cx='12' cy='12' r='10'%3E%3C/circle%3E%3Cline x1='12' y1='8' x2='12' y2='12'%3E%3C/line%3E%3Cline x1='12' y1='16' x2='12.01' y2='16'%3E%3C/line%3E%3C/svg%3E\")}[data-theme=dark] input:is([type=submit],[type=button],[type=reset],[type=checkbox],[type=radio],[type=file]){--pico-form-element-focus-color:var(--pico-primary-focus)}[data-theme=dark] .pico details summary[role=button].contrast:not(.outline):after,[data-theme=dark] .pico [aria-busy=true]:not(input,select,textarea).contrast:is(button,[type=submit],[type=button],[type=reset],[role=button]):not(.outline):before{filter:brightness(0)}.pico [type=checkbox],.pico [type=radio],.pico [type=range],.pico progress{accent-color:var(--pico-primary)}*,:after,:before{box-sizing:border-box;background-repeat:no-repeat}:after,:before{text-decoration:inherit;vertical-align:inherit}:where(:host),:where(:root){-webkit-tap-highlight-color:transparent;-webkit-text-size-adjust:100%;-moz-text-size-adjust:100%;text-size-adjust:100%;background-color:var(--pico-background-color);color:var(--pico-color);font-weight:var(--pico-font-weight);font-size:var(--pico-font-size);line-height:var(--pico-line-height);font-family:var(--pico-font-family);text-underline-offset:var(--pico-text-underline-offset);text-rendering:optimizelegibility;overflow-wrap:break-word;-moz-tab-size:4;-o-tab-size:4;tab-size:4}body{width:100%;margin:0}main{display:block}.pico body>footer,.pico body>header,.pico body>main{padding-block:var(--pico-block-spacing-vertical)}.pico section{margin-bottom:var(--pico-block-spacing-vertical)}.container,.container-fluid{width:100%;padding-right:var(--pico-spacing);padding-left:var(--pico-spacing);margin-left:auto;margin-right:auto}@media (width>=576px){.container{max-width:510px;padding-left:0;padding-right:0}}@media (width>=768px){.container{max-width:700px}}@media (width>=1024px){.container{max-width:950px}}@media (width>=1280px){.container{max-width:1200px}}@media (width>=1536px){.container{max-width:1450px}}.grid{grid-column-gap:var(--pico-grid-column-gap);grid-row-gap:var(--pico-grid-row-gap);grid-template-columns:1fr;display:grid}@media (width>=768px){.grid{grid-template-columns:repeat(auto-fit,minmax(0%,1fr))}}.grid>*{min-width:0}.pico .overflow-auto{overflow:auto}.pico b,.pico strong{font-weight:bolder}.pico sub,.pico sup{vertical-align:baseline;font-size:.75em;line-height:0;position:relative}.pico sub{bottom:-.25em}.pico sup{top:-.5em}.pico address,.pico blockquote,.pico dl,.pico ol,.pico p,.pico pre,.pico table,.pico ul{margin-top:0;margin-bottom:var(--pico-typography-spacing-vertical);color:var(--pico-color);font-style:normal;font-weight:var(--pico-font-weight)}.pico h1,.pico h2,.pico h3,.pico h4,.pico h5,.pico h6{margin-top:0;margin-bottom:var(--pico-typography-spacing-vertical);color:var(--pico-color);font-weight:var(--pico-font-weight);font-size:var(--pico-font-size);line-height:var(--pico-line-height);font-family:var(--pico-font-family)}.pico h1{--pico-color:var(--pico-h1-color)}.pico h2{--pico-color:var(--pico-h2-color)}.pico h3{--pico-color:var(--pico-h3-color)}.pico h4{--pico-color:var(--pico-h4-color)}.pico h5{--pico-color:var(--pico-h5-color)}.pico h6{--pico-color:var(--pico-h6-color)}.pico :where(article,address,blockquote,dl,figure,form,ol,p,pre,table,ul)~:is(h1,h2,h3,h4,h5,h6){margin-top:var(--pico-typography-spacing-top)}.pico p,.pico hgroup{margin-bottom:var(--pico-typography-spacing-vertical)}.pico hgroup>*{margin-top:0;margin-bottom:0}.pico hgroup>:not(:first-child):last-child{--pico-color:var(--pico-muted-color);--pico-font-weight:unset;font-size:1rem}.pico :where(ol,ul) li{margin-bottom:calc(var(--pico-typography-spacing-vertical) * .25)}.pico :where(dl,ol,ul) :where(dl,ol,ul){margin:0;margin-top:calc(var(--pico-typography-spacing-vertical) * .25)}.pico ul li{list-style:square}.pico mark{background-color:var(--pico-mark-background-color);color:var(--pico-mark-color);vertical-align:baseline;padding:.125rem .25rem}.pico blockquote{margin:var(--pico-typography-spacing-vertical) 0;padding:var(--pico-spacing);border-right:none;border-left:.25rem solid var(--pico-blockquote-border-color);border-inline-start:.25rem solid var(--pico-blockquote-border-color);border-inline-end:none;display:block}.pico blockquote footer{margin-top:calc(var(--pico-typography-spacing-vertical) * .5);color:var(--pico-blockquote-footer-color)}.pico abbr[title]{cursor:help;border-bottom:1px dotted;text-decoration:none}.pico ins{color:var(--pico-ins-color);text-decoration:none}.pico del{color:var(--pico-del-color)}.pico ::-moz-selection{background-color:var(--pico-text-selection-color)}.pico ::selection{background-color:var(--pico-text-selection-color)}.pico :where(a:not([role=button])),.pico [role=link]{--pico-color:var(--pico-primary);--pico-background-color:transparent;--pico-underline:var(--pico-primary-underline);background-color:var(--pico-background-color);color:var(--pico-color);-webkit-text-decoration:var(--pico-text-decoration);text-decoration:var(--pico-text-decoration);text-decoration-color:var(--pico-underline);text-underline-offset:.125em;transition:background-color var(--pico-transition),color var(--pico-transition),box-shadow var(--pico-transition),-webkit-text-decoration var(--pico-transition);transition:background-color var(--pico-transition),color var(--pico-transition),text-decoration var(--pico-transition),box-shadow var(--pico-transition);transition:background-color var(--pico-transition),color var(--pico-transition),text-decoration var(--pico-transition),box-shadow var(--pico-transition),-webkit-text-decoration var(--pico-transition);outline:0}.pico :where(a:not([role=button])):is([aria-current]:not([aria-current=false]),:hover,:active,:focus),.pico [role=link]:is([aria-current]:not([aria-current=false]),:hover,:active,:focus){--pico-color:var(--pico-primary-hover);--pico-underline:var(--pico-primary-hover-underline);--pico-text-decoration:underline}.pico :where(a:not([role=button])):focus-visible,.pico [role=link]:focus-visible{box-shadow:0 0 0 var(--pico-outline-width) var(--pico-primary-focus)}.pico :where(a:not([role=button])).secondary,.pico [role=link].secondary{--pico-color:var(--pico-secondary);--pico-underline:var(--pico-secondary-underline)}.pico :where(a:not([role=button])).secondary:is([aria-current]:not([aria-current=false]),:hover,:active,:focus),.pico [role=link].secondary:is([aria-current]:not([aria-current=false]),:hover,:active,:focus){--pico-color:var(--pico-secondary-hover);--pico-underline:var(--pico-secondary-hover-underline)}.pico :where(a:not([role=button])).contrast,.pico [role=link].contrast{--pico-color:var(--pico-contrast);--pico-underline:var(--pico-contrast-underline)}.pico :where(a:not([role=button])).contrast:is([aria-current]:not([aria-current=false]),:hover,:active,:focus),.pico [role=link].contrast:is([aria-current]:not([aria-current=false]),:hover,:active,:focus){--pico-color:var(--pico-contrast-hover);--pico-underline:var(--pico-contrast-hover-underline)}.pico a[role=button]{display:inline-block}.pico button{text-transform:none;margin:0;font-family:inherit;overflow:visible}.pico [type=button],.pico [type=reset],.pico [type=submit],.pico button{-webkit-appearance:button}.pico [role=button],.pico [type=button],.pico [type=file]::file-selector-button,.pico [type=reset],.pico [type=submit],.pico button{--pico-background-color:var(--pico-primary-background);--pico-border-color:var(--pico-primary-border);--pico-color:var(--pico-primary-inverse);--pico-box-shadow:var(--pico-button-box-shadow,0 0 0 #0000);padding:var(--pico-form-element-spacing-vertical) var(--pico-form-element-spacing-horizontal);border:var(--pico-border-width) solid var(--pico-border-color);border-radius:var(--pico-border-radius);background-color:var(--pico-background-color);box-shadow:var(--pico-box-shadow);color:var(--pico-color);font-weight:var(--pico-font-weight);font-size:1rem;line-height:var(--pico-line-height);text-align:center;cursor:pointer;-webkit-user-select:none;-moz-user-select:none;user-select:none;transition:background-color var(--pico-transition),border-color var(--pico-transition),color var(--pico-transition),box-shadow var(--pico-transition);outline:0;text-decoration:none}.pico [role=button]:is(:hover,:active,:focus),.pico [role=button][aria-current]:not([aria-current=false]),.pico [type=button]:is(:hover,:active,:focus),.pico [type=button][aria-current]:not([aria-current=false]),.pico [type=file]::file-selector-button:is(:hover,:active,:focus),.pico [type=file]::file-selector-button:is(),.pico [type=reset]:is(:hover,:active,:focus),.pico [type=reset][aria-current]:not([aria-current=false]),.pico [type=submit]:is(:hover,:active,:focus),.pico [type=submit][aria-current]:not([aria-current=false]),.pico button:is(:hover,:active,:focus),.pico button[aria-current]:not([aria-current=false]){--pico-background-color:var(--pico-primary-hover-background);--pico-border-color:var(--pico-primary-hover-border);--pico-box-shadow:var(--pico-button-hover-box-shadow,0 0 0 #0000);--pico-color:var(--pico-primary-inverse)}.pico [role=button]:focus,.pico [role=button][aria-current]:not([aria-current=false]):focus,.pico [type=button]:focus,.pico [type=button][aria-current]:not([aria-current=false]):focus,.pico [type=file]::file-selector-button:focus,.pico [type=file]::file-selector-button:is():focus,.pico [type=reset]:focus,.pico [type=reset][aria-current]:not([aria-current=false]):focus,.pico [type=submit]:focus,.pico [type=submit][aria-current]:not([aria-current=false]):focus,.pico button:focus,.pico button[aria-current]:not([aria-current=false]):focus{--pico-box-shadow:var(--pico-button-hover-box-shadow,0 0 0 #0000),0 0 0 var(--pico-outline-width) var(--pico-primary-focus)}.pico [type=button],.pico [type=reset],.pico [type=submit]{margin-bottom:var(--pico-spacing)}.pico :is(button,[type=submit],[type=button],[role=button]).secondary,.pico [type=file]::file-selector-button,.pico [type=reset]{--pico-background-color:var(--pico-secondary-background);--pico-border-color:var(--pico-secondary-border);--pico-color:var(--pico-secondary-inverse);cursor:pointer}.pico :is(button,[type=submit],[type=button],[role=button]).secondary:is([aria-current]:not([aria-current=false]),:hover,:active,:focus),.pico [type=file]::file-selector-button:is(:hover,:active,:focus),.pico [type=reset]:is([aria-current]:not([aria-current=false]),:hover,:active,:focus){--pico-background-color:var(--pico-secondary-hover-background);--pico-border-color:var(--pico-secondary-hover-border);--pico-color:var(--pico-secondary-inverse)}.pico :is(button,[type=submit],[type=button],[role=button]).secondary:focus,.pico :is(button,[type=submit],[type=button],[role=button]).secondary[aria-current]:not([aria-current=false]):focus,.pico [type=file]::file-selector-button:focus,.pico [type=file]::file-selector-button:is():focus,.pico [type=reset]:focus,.pico [type=reset][aria-current]:not([aria-current=false]):focus{--pico-box-shadow:var(--pico-button-hover-box-shadow,0 0 0 #0000),0 0 0 var(--pico-outline-width) var(--pico-secondary-focus)}.pico :is(button,[type=submit],[type=button],[role=button]).contrast{--pico-background-color:var(--pico-contrast-background);--pico-border-color:var(--pico-contrast-border);--pico-color:var(--pico-contrast-inverse)}.pico :is(button,[type=submit],[type=button],[role=button]).contrast:is([aria-current]:not([aria-current=false]),:hover,:active,:focus){--pico-background-color:var(--pico-contrast-hover-background);--pico-border-color:var(--pico-contrast-hover-border);--pico-color:var(--pico-contrast-inverse)}.pico :is(button,[type=submit],[type=button],[role=button]).contrast:focus,.pico :is(button,[type=submit],[type=button],[role=button]).contrast[aria-current]:not([aria-current=false]):focus{--pico-box-shadow:var(--pico-button-hover-box-shadow,0 0 0 #0000),0 0 0 var(--pico-outline-width) var(--pico-contrast-focus)}.pico :is(button,[type=submit],[type=button],[role=button]).outline,[type=reset].outline{--pico-background-color:transparent;--pico-color:var(--pico-primary);--pico-border-color:var(--pico-primary)}.pico :is(button,[type=submit],[type=button],[role=button]).outline:is([aria-current]:not([aria-current=false]),:hover,:active,:focus),[type=reset].outline:is([aria-current]:not([aria-current=false]),:hover,:active,:focus){--pico-background-color:transparent;--pico-color:var(--pico-primary-hover);--pico-border-color:var(--pico-primary-hover)}.pico :is(button,[type=submit],[type=button],[role=button]).outline.secondary,[type=reset].outline{--pico-color:var(--pico-secondary);--pico-border-color:var(--pico-secondary)}.pico :is(button,[type=submit],[type=button],[role=button]).outline.secondary:is([aria-current]:not([aria-current=false]),:hover,:active,:focus),[type=reset].outline:is([aria-current]:not([aria-current=false]),:hover,:active,:focus){--pico-color:var(--pico-secondary-hover);--pico-border-color:var(--pico-secondary-hover)}.pico :is(button,[type=submit],[type=button],[role=button]).outline.contrast{--pico-color:var(--pico-contrast);--pico-border-color:var(--pico-contrast)}.pico :is(button,[type=submit],[type=button],[role=button]).outline.contrast:is([aria-current]:not([aria-current=false]),:hover,:active,:focus){--pico-color:var(--pico-contrast-hover);--pico-border-color:var(--pico-contrast-hover)}.pico :where(button,[type=submit],[type=reset],[type=button],[role=button])[disabled],.pico :where(fieldset[disabled]) :is(button,[type=submit],[type=button],[type=reset],[role=button]){opacity:.5;pointer-events:none}.pico :where(table){border-collapse:collapse;border-spacing:0;text-indent:0;width:100%}.pico td,.pico th{padding:calc(var(--pico-spacing)/ 2) var(--pico-spacing);border-bottom:var(--pico-border-width) solid var(--pico-table-border-color);background-color:var(--pico-background-color);color:var(--pico-color);font-weight:var(--pico-font-weight);text-align:left;text-align:start}.pico tfoot td,.pico tfoot th{border-top:var(--pico-border-width) solid var(--pico-table-border-color);border-bottom:0}.pico table.striped tbody tr:nth-child(odd) td,.pico table.striped tbody tr:nth-child(odd) th{background-color:var(--pico-table-row-stripped-background-color)}.pico :where(audio,canvas,iframe,img,svg,video){vertical-align:middle}.pico audio,.pico video{display:inline-block}.pico audio:not([controls]){height:0;display:none}.pico :where(iframe){border-style:none}.pico img{border-style:none;max-width:100%;height:auto}.pico :where(svg:not([fill])){fill:currentColor}.pico svg:not(:host),.pico svg:not(:root){overflow:hidden}.pico code,.pico kbd,.pico pre,.pico samp{font-size:.875em;font-family:var(--pico-font-family)}.pico pre code,.pico pre samp{font-size:inherit;font-family:inherit}.pico pre{-ms-overflow-style:scrollbar;overflow:auto}.pico code,.pico kbd,.pico pre,.pico samp{border-radius:var(--pico-border-radius);background:var(--pico-code-background-color);color:var(--pico-code-color);font-weight:var(--pico-font-weight);line-height:initial}.pico code,.pico kbd,.pico samp{padding:.375rem;display:inline-block}.pico pre{margin-bottom:var(--pico-spacing);display:block;overflow-x:auto}.pico pre>code,.pico pre>samp{padding:var(--pico-spacing);line-height:var(--pico-line-height);background:0 0;display:block}.pico kbd{background-color:var(--pico-code-kbd-background-color);color:var(--pico-code-kbd-color);vertical-align:baseline}.pico figure{margin:0;padding:0;display:block}.pico figure figcaption{padding:calc(var(--pico-spacing) * .5) 0;color:var(--pico-muted-color)}.pico hr{height:0;margin:var(--pico-typography-spacing-vertical) 0;border:0;border-top:1px solid var(--pico-muted-border-color);color:inherit}.pico [hidden],.pico template{display:none!important}.pico canvas{display:inline-block}.pico input,.pico optgroup,.pico select,.pico textarea{font-size:1rem;line-height:var(--pico-line-height);letter-spacing:inherit;margin:0;font-family:inherit}.pico input{overflow:visible}.pico select{text-transform:none}.pico legend{max-width:100%;color:inherit;white-space:normal;padding:0}.pico textarea{overflow:auto}.pico [type=checkbox],.pico [type=radio]{padding:0}.pico ::-webkit-inner-spin-button,.pico ::-webkit-outer-spin-button{height:auto}.pico [type=search]{-webkit-appearance:textfield;outline-offset:-2px}.pico [type=search]::-webkit-search-decoration{-webkit-appearance:none}.pico ::-webkit-file-upload-button{-webkit-appearance:button;font:inherit}.pico ::-moz-focus-inner{border-style:none;padding:0}.pico :-moz-focusring{outline:0}.pico :-moz-ui-invalid{box-shadow:none}.pico ::-ms-expand{display:none}.pico [type=file],.pico [type=range]{border-width:0;padding:0}.pico input:not([type=checkbox],[type=radio],[type=range]){height:calc(1rem * var(--pico-line-height) + var(--pico-form-element-spacing-vertical) * 2 + var(--pico-border-width) * 2)}.pico fieldset{width:100%;margin:0;margin-bottom:var(--pico-spacing);border:0;padding:0}.pico fieldset legend,.pico label{margin-bottom:calc(var(--pico-spacing) * .375);color:var(--pico-color);font-weight:var(--pico-form-label-font-weight,var(--pico-font-weight));display:block}.pico fieldset legend{margin-bottom:calc(var(--pico-spacing) * .5)}.pico button[type=submit],.pico input:not([type=checkbox],[type=radio]),.pico select,.pico textarea{width:100%}.pico input:not([type=checkbox],[type=radio],[type=range],[type=file]),.pico select,.pico textarea{-webkit-appearance:none;-moz-appearance:none;appearance:none;padding:var(--pico-form-element-spacing-vertical) var(--pico-form-element-spacing-horizontal)}.pico input,.pico select,.pico textarea{--pico-background-color:var(--pico-form-element-background-color);--pico-border-color:var(--pico-form-element-border-color);--pico-color:var(--pico-form-element-color);--pico-box-shadow:none;border:var(--pico-border-width) solid var(--pico-border-color);border-radius:var(--pico-border-radius);background-color:var(--pico-background-color);box-shadow:var(--pico-box-shadow);color:var(--pico-color);font-weight:var(--pico-font-weight);transition:background-color var(--pico-transition),border-color var(--pico-transition),color var(--pico-transition),box-shadow var(--pico-transition);outline:0}.pico :where(select,textarea):not([readonly]):is(:active,:focus),.pico input:not([type=submit],[type=button],[type=reset],[type=checkbox],[type=radio],[readonly]):is(:active,:focus){--pico-background-color:var(--pico-form-element-active-background-color)}.pico :where(select,textarea):not([readonly]):is(:active,:focus),.pico input:not([type=submit],[type=button],[type=reset],[role=switch],[readonly]):is(:active,:focus){--pico-border-color:var(--pico-form-element-active-border-color)}.pico :where(select,textarea):not([readonly]):focus,.pico input:not([type=submit],[type=button],[type=reset],[type=range],[type=file],[readonly]):focus{--pico-box-shadow:0 0 0 var(--pico-outline-width) var(--pico-form-element-focus-color)}.pico :where(fieldset[disabled]) :is(input:not([type=submit],[type=button],[type=reset]),select,textarea),.pico input:not([type=submit],[type=button],[type=reset])[disabled],.pico label[aria-disabled=true],.pico select[disabled],.pico textarea[disabled]{opacity:var(--pico-form-element-disabled-opacity);pointer-events:none}.pico label[aria-disabled=true] input[disabled]{opacity:1}.pico :where(input,select,textarea):not([type=checkbox],[type=radio],[type=date],[type=datetime-local],[type=month],[type=time],[type=week],[type=range])[aria-invalid]{padding-left:var(--pico-form-element-spacing-horizontal);background-position:right .75rem center;background-repeat:no-repeat;background-size:1rem;padding-right:calc(var(--pico-form-element-spacing-horizontal) + 1.5rem)!important;padding-inline-start:var(--pico-form-element-spacing-horizontal)!important;padding-inline-end:calc(var(--pico-form-element-spacing-horizontal) + 1.5rem)!important}.pico :where(input,select,textarea):not([type=checkbox],[type=radio],[type=date],[type=datetime-local],[type=month],[type=time],[type=week],[type=range])[aria-invalid=false]:not(select){background-image:var(--pico-icon-valid)}.pico :where(input,select,textarea):not([type=checkbox],[type=radio],[type=date],[type=datetime-local],[type=month],[type=time],[type=week],[type=range])[aria-invalid=true]:not(select){background-image:var(--pico-icon-invalid)}.pico :where(input,select,textarea)[aria-invalid=false]{--pico-border-color:var(--pico-form-element-valid-border-color)}.pico :where(input,select,textarea)[aria-invalid=false]:is(:active,:focus){--pico-border-color:var(--pico-form-element-valid-active-border-color)!important}.pico :where(input,select,textarea)[aria-invalid=false]:is(:active,:focus):not([type=checkbox],[type=radio]){--pico-box-shadow:0 0 0 var(--pico-outline-width) var(--pico-form-element-valid-focus-color)!important}.pico :where(input,select,textarea)[aria-invalid=true]{--pico-border-color:var(--pico-form-element-invalid-border-color)}.pico :where(input,select,textarea)[aria-invalid=true]:is(:active,:focus){--pico-border-color:var(--pico-form-element-invalid-active-border-color)!important}.pico :where(input,select,textarea)[aria-invalid=true]:is(:active,:focus):not([type=checkbox],[type=radio]){--pico-box-shadow:0 0 0 var(--pico-outline-width) var(--pico-form-element-invalid-focus-color)!important}[dir=rtl] .pico :where(input,select,textarea):not([type=checkbox],[type=radio]):is([aria-invalid],[aria-invalid=true],[aria-invalid=false]){background-position:.75rem}.pico input::-webkit-input-placeholder,.pico input::placeholder,.pico select:invalid,.pico textarea::-webkit-input-placeholder,.pico textarea::placeholder{color:var(--pico-form-element-placeholder-color);opacity:1}.pico input:not([type=checkbox],[type=radio]),.pico select,.pico textarea{margin-bottom:var(--pico-spacing)}.pico select::-ms-expand{background-color:#0000;border:0}.pico select:not([multiple],[size]){padding-right:calc(var(--pico-form-element-spacing-horizontal) + 1.5rem);padding-left:var(--pico-form-element-spacing-horizontal);background-image:var(--pico-icon-chevron);background-position:right .75rem center;background-repeat:no-repeat;background-size:1rem;padding-inline-start:var(--pico-form-element-spacing-horizontal);padding-inline-end:calc(var(--pico-form-element-spacing-horizontal) + 1.5rem)}.pico select[multiple] option:checked{background:var(--pico-form-element-selected-background-color);color:var(--pico-form-element-color)}[dir=rtl] .pico select:not([multiple],[size]){background-position:.75rem}.pico textarea{resize:vertical;display:block}.pico textarea[aria-invalid]{--pico-icon-height:calc(1rem * var(--pico-line-height) + var(--pico-form-element-spacing-vertical) * 2 + var(--pico-border-width) * 2);background-position:right .75rem top!important;background-size:1rem var(--pico-icon-height)!important}.pico :where(input,select,textarea,fieldset,.grid)+small{width:100%;margin-top:calc(var(--pico-spacing) * -.75);margin-bottom:var(--pico-spacing);color:var(--pico-muted-color);display:block}.pico :where(input,select,textarea,fieldset,.grid)[aria-invalid=false]+small{color:var(--pico-ins-color)}.pico :where(input,select,textarea,fieldset,.grid)[aria-invalid=true]+small{color:var(--pico-del-color)}.pico label>:where(input,select,textarea){margin-top:calc(var(--pico-spacing) * .25)}.pico label:has([type=checkbox],[type=radio]){cursor:pointer;width:fit-content}.pico [type=checkbox],.pico [type=radio]{-webkit-appearance:none;-moz-appearance:none;appearance:none;margin-top:-.125em;border-width:var(--pico-border-width);vertical-align:middle;cursor:pointer;width:1.25em;height:1.25em;margin-inline-end:.5em}.pico [type=checkbox]::-ms-check,.pico [type=radio]::-ms-check{display:none}.pico [type=checkbox]:checked,.pico [type=checkbox]:checked:active,.pico [type=checkbox]:checked:focus,.pico [type=radio]:checked,.pico [type=radio]:checked:active,.pico [type=radio]:checked:focus{--pico-background-color:var(--pico-primary-background);--pico-border-color:var(--pico-primary-border);background-image:var(--pico-icon-checkbox);background-position:50%;background-repeat:no-repeat;background-size:.75em}.pico [type=checkbox]~label,.pico [type=radio]~label{cursor:pointer;margin-bottom:0;display:inline-block}.pico [type=checkbox]~label:not(:last-of-type),.pico [type=radio]~label:not(:last-of-type){margin-inline-end:1em}.pico [type=checkbox]:indeterminate{--pico-background-color:var(--pico-primary-background);--pico-border-color:var(--pico-primary-border);background-image:var(--pico-icon-minus);background-position:50%;background-repeat:no-repeat;background-size:.75em}.pico [type=radio]{border-radius:50%}.pico [type=radio]:checked,.pico [type=radio]:checked:active,.pico [type=radio]:checked:focus{--pico-background-color:var(--pico-primary-inverse);background-image:none;border-width:.35em}.pico [type=checkbox][role=switch]{--pico-background-color:var(--pico-switch-background-color);--pico-color:var(--pico-switch-color);border:var(--pico-border-width) solid var(--pico-border-color);background-color:var(--pico-background-color);border-radius:1.25em;width:2.25em;height:1.25em;line-height:1.25em}.pico [type=checkbox][role=switch]:not([aria-invalid]){--pico-border-color:var(--pico-switch-background-color)}.pico [type=checkbox][role=switch]:before{aspect-ratio:1;background-color:var(--pico-color);height:100%;box-shadow:var(--pico-switch-thumb-box-shadow);content:\"\";border-radius:50%;transition:margin .1s ease-in-out;display:block}.pico [type=checkbox][role=switch]:focus{--pico-background-color:var(--pico-switch-background-color);--pico-border-color:var(--pico-switch-background-color)}.pico [type=checkbox][role=switch]:checked{--pico-background-color:var(--pico-switch-checked-background-color);--pico-border-color:var(--pico-switch-checked-background-color);background-image:none}.pico [type=checkbox][role=switch]:checked:before{margin-inline-start:1em}.pico [type=checkbox][role=switch][disabled]{--pico-background-color:var(--pico-border-color)}.pico [type=checkbox][aria-invalid=false]:checked,.pico [type=checkbox][aria-invalid=false]:checked:active,.pico [type=checkbox][aria-invalid=false]:checked:focus,.pico [type=checkbox][role=switch][aria-invalid=false]:checked,.pico [type=checkbox][role=switch][aria-invalid=false]:checked:active,.pico [type=checkbox][role=switch][aria-invalid=false]:checked:focus{--pico-background-color:var(--pico-form-element-valid-border-color)}.pico [type=checkbox]:checked:active[aria-invalid=true],.pico [type=checkbox]:checked:focus[aria-invalid=true],.pico [type=checkbox]:checked[aria-invalid=true],.pico [type=checkbox][role=switch]:checked:active[aria-invalid=true],.pico [type=checkbox][role=switch]:checked:focus[aria-invalid=true],.pico [type=checkbox][role=switch]:checked[aria-invalid=true]{--pico-background-color:var(--pico-form-element-invalid-border-color)}.pico [type=checkbox][aria-invalid=false]:checked,.pico [type=checkbox][aria-invalid=false]:checked:active,.pico [type=checkbox][aria-invalid=false]:checked:focus,.pico [type=checkbox][role=switch][aria-invalid=false]:checked,.pico [type=checkbox][role=switch][aria-invalid=false]:checked:active,.pico [type=checkbox][role=switch][aria-invalid=false]:checked:focus,.pico [type=radio][aria-invalid=false]:checked,.pico [type=radio][aria-invalid=false]:checked:active,.pico [type=radio][aria-invalid=false]:checked:focus{--pico-border-color:var(--pico-form-element-valid-border-color)}.pico [type=checkbox]:checked:active[aria-invalid=true],.pico [type=checkbox]:checked:focus[aria-invalid=true],.pico [type=checkbox]:checked[aria-invalid=true],.pico [type=checkbox][role=switch]:checked:active[aria-invalid=true],.pico [type=checkbox][role=switch]:checked:focus[aria-invalid=true],.pico [type=checkbox][role=switch]:checked[aria-invalid=true],.pico [type=radio]:checked:active[aria-invalid=true],.pico [type=radio]:checked:focus[aria-invalid=true],.pico [type=radio]:checked[aria-invalid=true]{--pico-border-color:var(--pico-form-element-invalid-border-color)}.pico [type=color]::-webkit-color-swatch-wrapper{padding:0}.pico [type=color]::-moz-focus-inner{padding:0}.pico [type=color]::-webkit-color-swatch{border-radius:calc(var(--pico-border-radius) * .5);border:0}.pico [type=color]::-moz-color-swatch{border-radius:calc(var(--pico-border-radius) * .5);border:0}.pico input:not([type=checkbox],[type=radio],[type=range],[type=file]):is([type=date],[type=datetime-local],[type=month],[type=time],[type=week]){--pico-icon-position:.75rem;--pico-icon-width:1rem;padding-right:calc(var(--pico-icon-width) + var(--pico-icon-position));background-image:var(--pico-icon-date);background-position:center right var(--pico-icon-position);background-size:var(--pico-icon-width) auto;background-repeat:no-repeat}.pico input:not([type=checkbox],[type=radio],[type=range],[type=file])[type=time]{background-image:var(--pico-icon-time)}.pico [type=date]::-webkit-calendar-picker-indicator,.pico [type=datetime-local]::-webkit-calendar-picker-indicator,.pico [type=month]::-webkit-calendar-picker-indicator,.pico [type=time]::-webkit-calendar-picker-indicator,.pico [type=week]::-webkit-calendar-picker-indicator{width:var(--pico-icon-width);margin-right:calc(var(--pico-icon-width) * -1);margin-left:var(--pico-icon-position);opacity:0}@-moz-document url-prefix(){.pico [type=date],.pico [type=datetime-local],.pico [type=month],.pico [type=time],.pico [type=week]{padding-right:var(--pico-form-element-spacing-horizontal)!important;background-image:none!important}}[dir=rtl] .pico :is([type=date],[type=datetime-local],[type=month],[type=time],[type=week]){text-align:right}.pico [type=file]{--pico-color:var(--pico-muted-color);margin-left:calc(var(--pico-outline-width) * -1);padding:calc(var(--pico-form-element-spacing-vertical) * .5) 0;padding-left:var(--pico-outline-width);background:0 0;border:0;border-radius:0}.pico [type=file]::file-selector-button{margin-right:calc(var(--pico-spacing)/ 2);padding:calc(var(--pico-form-element-spacing-vertical) * .5) var(--pico-form-element-spacing-horizontal)}.pico [type=file]:is(:hover,:active,:focus)::file-selector-button{--pico-background-color:var(--pico-secondary-hover-background);--pico-border-color:var(--pico-secondary-hover-border)}.pico [type=file]:focus::file-selector-button{--pico-box-shadow:var(--pico-button-hover-box-shadow,0 0 0 #0000),0 0 0 var(--pico-outline-width) var(--pico-secondary-focus)}.pico [type=range]{-webkit-appearance:none;-moz-appearance:none;appearance:none;background:0 0;width:100%;height:1.25rem}.pico [type=range]::-webkit-slider-runnable-track{border-radius:var(--pico-border-radius);background-color:var(--pico-range-border-color);width:100%;height:.375rem;-webkit-transition:background-color var(--pico-transition),box-shadow var(--pico-transition);transition:background-color var(--pico-transition),box-shadow var(--pico-transition)}.pico [type=range]::-moz-range-track{border-radius:var(--pico-border-radius);background-color:var(--pico-range-border-color);width:100%;height:.375rem;-moz-transition:background-color var(--pico-transition),box-shadow var(--pico-transition);transition:background-color var(--pico-transition),box-shadow var(--pico-transition)}.pico [type=range]::-ms-track{border-radius:var(--pico-border-radius);background-color:var(--pico-range-border-color);width:100%;height:.375rem;-ms-transition:background-color var(--pico-transition),box-shadow var(--pico-transition);transition:background-color var(--pico-transition),box-shadow var(--pico-transition)}.pico [type=range]::-webkit-slider-thumb{-webkit-appearance:none;border:2px solid var(--pico-range-thumb-border-color);background-color:var(--pico-range-thumb-color);cursor:pointer;width:1.25rem;height:1.25rem;-webkit-transition:background-color var(--pico-transition),transform var(--pico-transition);transition:background-color var(--pico-transition),transform var(--pico-transition);border-radius:50%;margin-top:-.4375rem}.pico [type=range]::-moz-range-thumb{-webkit-appearance:none;border:2px solid var(--pico-range-thumb-border-color);background-color:var(--pico-range-thumb-color);cursor:pointer;width:1.25rem;height:1.25rem;-moz-transition:background-color var(--pico-transition),transform var(--pico-transition);transition:background-color var(--pico-transition),transform var(--pico-transition);border-radius:50%;margin-top:-.4375rem}.pico [type=range]::-ms-thumb{-webkit-appearance:none;border:2px solid var(--pico-range-thumb-border-color);background-color:var(--pico-range-thumb-color);cursor:pointer;width:1.25rem;height:1.25rem;-ms-transition:background-color var(--pico-transition),transform var(--pico-transition);transition:background-color var(--pico-transition),transform var(--pico-transition);border-radius:50%;margin-top:-.4375rem}.pico [type=range]:active,.pico [type=range]:focus-within{--pico-range-border-color:var(--pico-range-active-border-color);--pico-range-thumb-color:var(--pico-range-thumb-active-color)}.pico [type=range]:active::-webkit-slider-thumb{transform:scale(1.25)}.pico [type=range]:active::-moz-range-thumb{transform:scale(1.25)}.pico [type=range]:active::-ms-thumb{transform:scale(1.25)}.pico input:not([type=checkbox],[type=radio],[type=range],[type=file])[type=search]{background-image:var(--pico-icon-search);background-position:center left calc(var(--pico-form-element-spacing-horizontal) + .125rem);background-repeat:no-repeat;background-size:1rem;padding-inline-start:calc(var(--pico-form-element-spacing-horizontal) + 1.75rem)}.pico input:not([type=checkbox],[type=radio],[type=range],[type=file])[type=search][aria-invalid]{background-position:1.125rem,right .75rem center;padding-inline-start:calc(var(--pico-form-element-spacing-horizontal) + 1.75rem)!important}.pico input:not([type=checkbox],[type=radio],[type=range],[type=file])[type=search][aria-invalid=false]{background-image:var(--pico-icon-search),var(--pico-icon-valid)}.pico input:not([type=checkbox],[type=radio],[type=range],[type=file])[type=search][aria-invalid=true]{background-image:var(--pico-icon-search),var(--pico-icon-invalid)}[dir=rtl] .pico :where(input):not([type=checkbox],[type=radio],[type=range],[type=file])[type=search]{background-position:right 1.125rem center}[dir=rtl] .pico :where(input):not([type=checkbox],[type=radio],[type=range],[type=file])[type=search][aria-invalid]{background-position:right 1.125rem center,.75rem}.pico details{margin-bottom:var(--pico-spacing);display:block}.pico details summary{cursor:pointer;transition:color var(--pico-transition);line-height:1rem;list-style-type:none}.pico details summary:not([role]){color:var(--pico-accordion-close-summary-color)}.pico details summary::-webkit-details-marker{display:none}.pico details summary::marker{display:none}.pico details summary::-moz-list-bullet{list-style-type:none}.pico details summary:after{width:1rem;height:1rem;float:right;background-image:var(--pico-icon-chevron);content:\"\";transition:transform var(--pico-transition);background-position:100%;background-repeat:no-repeat;background-size:1rem;margin-inline-start:calc(var(--pico-spacing,1rem) * .5);display:block;transform:rotate(-90deg)}.pico details summary:focus{outline:0}.pico details summary:focus:not([role]){color:var(--pico-accordion-active-summary-color)}.pico details summary:focus-visible:not([role]){outline:var(--pico-outline-width) solid var(--pico-primary-focus);outline-offset:calc(var(--pico-spacing,1rem) * .5);color:var(--pico-primary)}.pico details summary[role=button]{text-align:left;width:100%}.pico details summary[role=button]:after{height:calc(1rem * var(--pico-line-height,1.5))}.pico details[open]>summary{margin-bottom:var(--pico-spacing)}.pico details[open]>summary:not([role]):not(:focus){color:var(--pico-accordion-open-summary-color)}.pico details[open]>summary:after{transform:rotate(0)}[dir=rtl] .pico details summary{text-align:right}[dir=rtl] .pico details summary:after{float:left;background-position:0}.pico article{margin-bottom:var(--pico-block-spacing-vertical);padding:var(--pico-block-spacing-vertical) var(--pico-block-spacing-horizontal);border-radius:var(--pico-border-radius);background:var(--pico-card-background-color);box-shadow:var(--pico-card-box-shadow)}.pico article>footer,.pico article>header{margin-right:calc(var(--pico-block-spacing-horizontal) * -1);margin-left:calc(var(--pico-block-spacing-horizontal) * -1);padding:calc(var(--pico-block-spacing-vertical) * .66) var(--pico-block-spacing-horizontal);background-color:var(--pico-card-sectioning-background-color)}.pico article>header{margin-top:calc(var(--pico-block-spacing-vertical) * -1);margin-bottom:var(--pico-block-spacing-vertical);border-bottom:var(--pico-border-width) solid var(--pico-card-border-color);border-top-right-radius:var(--pico-border-radius);border-top-left-radius:var(--pico-border-radius)}.pico article>footer{margin-top:var(--pico-block-spacing-vertical);margin-bottom:calc(var(--pico-block-spacing-vertical) * -1);border-top:var(--pico-border-width) solid var(--pico-card-border-color);border-bottom-right-radius:var(--pico-border-radius);border-bottom-left-radius:var(--pico-border-radius)}.pico details.dropdown{border-bottom:none;position:relative}.pico details.dropdown>a:after,.pico details.dropdown>button:after,.pico details.dropdown>summary:after{width:1rem;height:calc(1rem * var(--pico-line-height,1.5));float:right;background-image:var(--pico-icon-chevron);content:\"\";background-position:100%;background-repeat:no-repeat;background-size:1rem;margin-inline-start:.25rem;display:block;transform:rotate(0)translate(.2rem)}.pico nav details.dropdown{margin-bottom:0}.pico details.dropdown>summary:not([role]){height:calc(1rem * var(--pico-line-height) + var(--pico-form-element-spacing-vertical) * 2 + var(--pico-border-width) * 2);padding:var(--pico-form-element-spacing-vertical) var(--pico-form-element-spacing-horizontal);border:var(--pico-border-width) solid var(--pico-form-element-border-color);border-radius:var(--pico-border-radius);background-color:var(--pico-form-element-background-color);color:var(--pico-form-element-placeholder-color);line-height:inherit;cursor:pointer;-webkit-user-select:none;-moz-user-select:none;user-select:none;transition:background-color var(--pico-transition),border-color var(--pico-transition),color var(--pico-transition),box-shadow var(--pico-transition)}.pico details.dropdown>summary:not([role]):active,.pico details.dropdown>summary:not([role]):focus{border-color:var(--pico-form-element-active-border-color);background-color:var(--pico-form-element-active-background-color)}.pico details.dropdown>summary:not([role]):focus{box-shadow:0 0 0 var(--pico-outline-width) var(--pico-form-element-focus-color)}.pico details.dropdown>summary:not([role]):focus-visible{outline:0}.pico details.dropdown>summary:not([role])[aria-invalid=false]{--pico-form-element-border-color:var(--pico-form-element-valid-border-color);--pico-form-element-active-border-color:var(--pico-form-element-valid-focus-color);--pico-form-element-focus-color:var(--pico-form-element-valid-focus-color)}.pico details.dropdown>summary:not([role])[aria-invalid=true]{--pico-form-element-border-color:var(--pico-form-element-invalid-border-color);--pico-form-element-active-border-color:var(--pico-form-element-invalid-focus-color);--pico-form-element-focus-color:var(--pico-form-element-invalid-focus-color)}.pico nav details.dropdown{margin:calc(var(--pico-nav-element-spacing-vertical) * -1) 0;display:inline}.pico nav details.dropdown>summary:after{transform:rotate(0)translate(0)}.pico nav details.dropdown>summary:not([role]){height:calc(1rem * var(--pico-line-height) + var(--pico-nav-link-spacing-vertical) * 2);padding:calc(var(--pico-nav-link-spacing-vertical) - var(--pico-border-width) * 2) var(--pico-nav-link-spacing-horizontal)}.pico nav details.dropdown>summary:not([role]):focus-visible{box-shadow:0 0 0 var(--pico-outline-width) var(--pico-primary-focus)}.pico details.dropdown>summary+ul{z-index:99;width:100%;min-width:fit-content;margin:0;margin-top:var(--pico-outline-width);border:var(--pico-border-width) solid var(--pico-dropdown-border-color);border-radius:var(--pico-border-radius);background-color:var(--pico-dropdown-background-color);box-shadow:var(--pico-dropdown-box-shadow);color:var(--pico-dropdown-color);white-space:nowrap;opacity:0;transition:opacity var(--pico-transition),transform 0s ease-in-out 1s;flex-direction:column;padding:0;display:flex;position:absolute;left:0}.pico details.dropdown>summary+ul[dir=rtl]{left:auto;right:0}.pico details.dropdown>summary+ul li{width:100%;padding:calc(var(--pico-form-element-spacing-vertical) * .5) var(--pico-form-element-spacing-horizontal);margin-bottom:0;list-style:none}.pico details.dropdown>summary+ul li:first-of-type{margin-top:calc(var(--pico-form-element-spacing-vertical) * .5)}.pico details.dropdown>summary+ul li:last-of-type{margin-bottom:calc(var(--pico-form-element-spacing-vertical) * .5)}.pico details.dropdown>summary+ul li a{margin:calc(var(--pico-form-element-spacing-vertical) * -.5) calc(var(--pico-form-element-spacing-horizontal) * -1);padding:calc(var(--pico-form-element-spacing-vertical) * .5) var(--pico-form-element-spacing-horizontal);color:var(--pico-dropdown-color);text-overflow:ellipsis;border-radius:0;text-decoration:none;display:block;overflow:hidden}.pico details.dropdown>summary+ul li a:active,.pico details.dropdown>summary+ul li a:focus,.pico details.dropdown>summary+ul li a:focus-visible,.pico details.dropdown>summary+ul li a:hover,.pico details.dropdown>summary+ul li a[aria-current]:not([aria-current=false]){background-color:var(--pico-dropdown-hover-background-color)}.pico details.dropdown>summary+ul li label{width:100%}.pico details.dropdown>summary+ul li:has(label):hover{background-color:var(--pico-dropdown-hover-background-color)}.pico details.dropdown[open]>summary{margin-bottom:0}.pico details.dropdown[open]>summary+ul{opacity:1;transition:opacity var(--pico-transition),transform 0s ease-in-out 0s;transform:scaleY(1)}.pico details.dropdown[open]>summary:before{z-index:1;content:\"\";cursor:default;background:0 0;width:100vw;height:100vh;display:block;position:fixed;inset:0}.pico label>details.dropdown{margin-top:calc(var(--pico-spacing) * .25)}.pico [role=group],.pico [role=search]{width:100%;margin-bottom:var(--pico-spacing);border-radius:var(--pico-border-radius);box-shadow:var(--pico-group-box-shadow,0 0 0 transparent);vertical-align:middle;transition:box-shadow var(--pico-transition);display:inline-flex;position:relative}.pico [role=group] input:not([type=checkbox],[type=radio]),.pico [role=group] select,.pico [role=group]>*,.pico [role=search] input:not([type=checkbox],[type=radio]),.pico [role=search] select,.pico [role=search]>*{flex:auto;margin-bottom:0;position:relative}.pico [role=group] input:not([type=checkbox],[type=radio]):not(:first-child),.pico [role=group] select:not(:first-child),.pico [role=group]>:not(:first-child),.pico [role=search] input:not([type=checkbox],[type=radio]):not(:first-child),.pico [role=search] select:not(:first-child),.pico [role=search]>:not(:first-child){border-top-left-radius:0;border-bottom-left-radius:0;margin-left:0}.pico [role=group] input:not([type=checkbox],[type=radio]):not(:last-child),.pico [role=group] select:not(:last-child),.pico [role=group]>:not(:last-child),.pico [role=search] input:not([type=checkbox],[type=radio]):not(:last-child),.pico [role=search] select:not(:last-child),.pico [role=search]>:not(:last-child){border-top-right-radius:0;border-bottom-right-radius:0}.pico [role=group] input:not([type=checkbox],[type=radio]):focus,.pico [role=group] select:focus,.pico [role=group]>:focus,.pico [role=search] input:not([type=checkbox],[type=radio]):focus,.pico [role=search] select:focus,.pico [role=search]>:focus{z-index:2}.pico [role=group] [role=button]:not(:first-child),.pico [role=group] [type=button]:not(:first-child),.pico [role=group] [type=reset]:not(:first-child),.pico [role=group] [type=submit]:not(:first-child),.pico [role=group] button:not(:first-child),.pico [role=group] input:not([type=checkbox],[type=radio]):not(:first-child),.pico [role=group] select:not(:first-child),.pico [role=search] [role=button]:not(:first-child),.pico [role=search] [type=button]:not(:first-child),.pico [role=search] [type=reset]:not(:first-child),.pico [role=search] [type=submit]:not(:first-child),.pico [role=search] button:not(:first-child),.pico [role=search] input:not([type=checkbox],[type=radio]):not(:first-child),.pico [role=search] select:not(:first-child){margin-left:calc(var(--pico-border-width) * -1)}.pico [role=group] [role=button],.pico [role=group] [type=button],.pico [role=group] [type=reset],.pico [role=group] [type=submit],.pico [role=group] button,.pico [role=search] [role=button],.pico [role=search] [type=button],.pico [role=search] [type=reset],.pico [role=search] [type=submit],.pico [role=search] button{width:auto}@supports selector(:has(*)){.pico [role=group]:has(button:focus,[type=submit]:focus,[type=button]:focus,[role=button]:focus),.pico [role=search]:has(button:focus,[type=submit]:focus,[type=button]:focus,[role=button]:focus){--pico-group-box-shadow:var(--pico-group-box-shadow-focus-with-button)}.pico [role=group]:has(button:focus,[type=submit]:focus,[type=button]:focus,[role=button]:focus) input:not([type=checkbox],[type=radio]),.pico [role=group]:has(button:focus,[type=submit]:focus,[type=button]:focus,[role=button]:focus) select,.pico [role=search]:has(button:focus,[type=submit]:focus,[type=button]:focus,[role=button]:focus) input:not([type=checkbox],[type=radio]),.pico [role=search]:has(button:focus,[type=submit]:focus,[type=button]:focus,[role=button]:focus) select{border-color:#0000}.pico [role=group]:has(input:not([type=submit],[type=button]):focus,select:focus),.pico [role=search]:has(input:not([type=submit],[type=button]):focus,select:focus){--pico-group-box-shadow:var(--pico-group-box-shadow-focus-with-input)}.pico [role=group]:has(input:not([type=submit],[type=button]):focus,select:focus) [role=button],.pico [role=group]:has(input:not([type=submit],[type=button]):focus,select:focus) [type=button],.pico [role=group]:has(input:not([type=submit],[type=button]):focus,select:focus) [type=submit],.pico [role=group]:has(input:not([type=submit],[type=button]):focus,select:focus) button,.pico [role=search]:has(input:not([type=submit],[type=button]):focus,select:focus) [role=button],.pico [role=search]:has(input:not([type=submit],[type=button]):focus,select:focus) [type=button],.pico [role=search]:has(input:not([type=submit],[type=button]):focus,select:focus) [type=submit],.pico [role=search]:has(input:not([type=submit],[type=button]):focus,select:focus) button{--pico-button-box-shadow:0 0 0 var(--pico-border-width) var(--pico-primary-border);--pico-button-hover-box-shadow:0 0 0 var(--pico-border-width) var(--pico-primary-hover-border)}.pico [role=group] [role=button]:focus,.pico [role=group] [type=button]:focus,.pico [role=group] [type=reset]:focus,.pico [role=group] [type=submit]:focus,.pico [role=group] button:focus,.pico [role=search] [role=button]:focus,.pico [role=search] [type=button]:focus,.pico [role=search] [type=reset]:focus,.pico [role=search] [type=submit]:focus,.pico [role=search] button:focus{box-shadow:none}}.pico [role=search]>:first-child{border-top-left-radius:5rem;border-bottom-left-radius:5rem}.pico [role=search]>:last-child{border-top-right-radius:5rem;border-bottom-right-radius:5rem}.pico [aria-busy=true]:not(input,select,textarea,html,form){white-space:nowrap}.pico [aria-busy=true]:not(input,select,textarea,html,form):before{background-image:var(--pico-icon-loading);content:\"\";vertical-align:-.125em;background-repeat:no-repeat;background-size:1em;width:1em;height:1em;display:inline-block}.pico [aria-busy=true]:not(input,select,textarea,html,form):not(:empty):before{margin-inline-end:calc(var(--pico-spacing) * .5)}.pico [aria-busy=true]:not(input,select,textarea,html,form):empty{text-align:center}.pico [role=button][aria-busy=true],.pico [type=button][aria-busy=true],.pico [type=reset][aria-busy=true],.pico [type=submit][aria-busy=true],.pico a[aria-busy=true],.pico button[aria-busy=true]{pointer-events:none}:host,:root{--pico-scrollbar-width:0px}.pico dialog{z-index:999;width:inherit;min-width:100%;height:inherit;min-height:100%;backdrop-filter:var(--pico-modal-overlay-backdrop-filter);background-color:var(--pico-modal-overlay-background-color);color:var(--pico-color);border:0;justify-content:center;align-items:center;padding:0;display:flex;position:fixed;inset:0}.pico dialog>article{width:100%;max-height:calc(100vh - var(--pico-spacing) * 2);margin:var(--pico-spacing);overflow:auto}@media (width>=576px){.pico dialog>article{max-width:510px}}@media (width>=768px){.pico dialog>article{max-width:700px}}.pico dialog>article>header>*{margin-bottom:0}.pico dialog>article>header .close,.pico dialog>article>header :is(a,button)[rel=prev]{margin:0;margin-left:var(--pico-spacing);float:right;padding:0}.pico dialog>article>footer{text-align:right}.pico dialog>article>footer [role=button],.pico dialog>article>footer button{margin-bottom:0}.pico dialog>article>footer [role=button]:not(:first-of-type),.pico dialog>article>footer button:not(:first-of-type){margin-left:calc(var(--pico-spacing) * .5)}.pico dialog>article .close,.pico dialog>article :is(a,button)[rel=prev]{width:1rem;height:1rem;margin-top:calc(var(--pico-spacing) * -1);margin-bottom:var(--pico-spacing);background-image:var(--pico-icon-close);opacity:.5;transition:opacity var(--pico-transition);background-color:#0000;background-position:50%;background-repeat:no-repeat;background-size:auto 1rem;border:none;margin-left:auto;display:block}.pico dialog>article .close:is([aria-current]:not([aria-current=false]),:hover,:active,:focus),.pico dialog>article :is(a,button)[rel=prev]:is([aria-current]:not([aria-current=false]),:hover,:active,:focus){opacity:1}.pico dialog:not([open]),.pico dialog[open=false]{display:none}.modal-is-open{padding-right:var(--pico-scrollbar-width,0);pointer-events:none;touch-action:none;overflow:hidden}.modal-is-open dialog{pointer-events:auto;touch-action:auto}:where(.modal-is-opening,.modal-is-closing) dialog,:where(.modal-is-opening,.modal-is-closing) dialog>article{animation-duration:.2s;animation-timing-function:ease-in-out;animation-fill-mode:both}:where(.modal-is-opening,.modal-is-closing) dialog{animation-name:modal-overlay;animation-duration:.8s}:where(.modal-is-opening,.modal-is-closing) dialog>article{animation-name:modal;animation-delay:.2s}.modal-is-closing dialog,.modal-is-closing dialog>article{animation-direction:reverse;animation-delay:0s}@keyframes modal-overlay{0%{backdrop-filter:none;background-color:#0000}}@keyframes modal{0%{opacity:0;transform:translateY(-100%)}}:where(nav li):before{float:left;content:\"​\"}.pico nav,.pico nav ul{display:flex}.pico nav{justify-content:space-between;overflow:visible}.pico nav ol,.pico nav ul{align-items:center;margin-bottom:0;padding:0;list-style:none}.pico nav ol:first-of-type,.pico nav ul:first-of-type{margin-left:calc(var(--pico-nav-element-spacing-horizontal) * -1)}.pico nav ol:last-of-type,.pico nav ul:last-of-type{margin-right:calc(var(--pico-nav-element-spacing-horizontal) * -1)}.pico nav li{padding:var(--pico-nav-element-spacing-vertical) var(--pico-nav-element-spacing-horizontal);margin:0;display:inline-block}.pico nav li :where(a,[role=link]){margin:calc(var(--pico-nav-link-spacing-vertical) * -1) calc(var(--pico-nav-link-spacing-horizontal) * -1);padding:var(--pico-nav-link-spacing-vertical) var(--pico-nav-link-spacing-horizontal);border-radius:var(--pico-border-radius);display:inline-block}.pico nav li :where(a,[role=link]):not(:hover){text-decoration:none}.pico nav li [role=button],.pico nav li [type=button],.pico nav li button,.pico nav li input:not([type=checkbox],[type=radio],[type=range],[type=file]),.pico nav li select{height:auto;margin-right:inherit;margin-bottom:0;margin-left:inherit;padding:calc(var(--pico-nav-link-spacing-vertical) - var(--pico-border-width) * 2) var(--pico-nav-link-spacing-horizontal)}.pico nav[aria-label=breadcrumb]{justify-content:start;align-items:center}.pico nav[aria-label=breadcrumb] ul li:not(:first-child){margin-inline-start:var(--pico-nav-link-spacing-horizontal)}.pico nav[aria-label=breadcrumb] ul li a{margin:calc(var(--pico-nav-link-spacing-vertical) * -1) 0;margin-inline-start:calc(var(--pico-nav-link-spacing-horizontal) * -1)}.pico nav[aria-label=breadcrumb] ul li:not(:last-child):after{width:calc(var(--pico-nav-link-spacing-horizontal) * 4);margin:0 calc(var(--pico-nav-link-spacing-horizontal) * -1);content:var(--pico-nav-breadcrumb-divider);color:var(--pico-muted-color);text-align:center;white-space:nowrap;text-decoration:none;display:inline-block;position:absolute}.pico nav[aria-label=breadcrumb] a[aria-current]:not([aria-current=false]){color:inherit;pointer-events:none;background-color:#0000;text-decoration:none}.pico aside li,.pico aside nav,.pico aside ol,.pico aside ul{display:block}.pico aside li{padding:calc(var(--pico-nav-element-spacing-vertical) * .5) var(--pico-nav-element-spacing-horizontal)}.pico aside li a{display:block}.pico aside li [role=button]{margin:inherit}[dir=rtl] .pico nav[aria-label=breadcrumb] ul li:not(:last-child) :after{content:\"\\\\\"}.pico progress{vertical-align:baseline;-webkit-appearance:none;-moz-appearance:none;appearance:none;width:100%;height:.5rem;margin-bottom:calc(var(--pico-spacing) * .5);border-radius:var(--pico-border-radius);background-color:var(--pico-progress-background-color);color:var(--pico-progress-color);border:0;display:inline-block;overflow:hidden}.pico progress::-webkit-progress-bar{border-radius:var(--pico-border-radius);background:0 0}.pico progress[value]::-webkit-progress-value{background-color:var(--pico-progress-color);-webkit-transition:inline-size var(--pico-transition);transition:inline-size var(--pico-transition)}.pico progress::-moz-progress-bar{background-color:var(--pico-progress-color)}@media (prefers-reduced-motion:no-preference){.pico progress:indeterminate{background:var(--pico-progress-background-color) linear-gradient(to right,var(--pico-progress-color) 30%,var(--pico-progress-background-color) 30%) top left/150% 150% no-repeat;animation:1s linear infinite progress-indeterminate}.pico progress:indeterminate[value]::-webkit-progress-value{background-color:#0000}.pico progress:indeterminate::-moz-progress-bar{background-color:#0000}[dir=rtl] .pico progress:indeterminate{animation-direction:reverse}}@keyframes progress-indeterminate{0%{background-position:200% 0}to{background-position:-200% 0}}.pico [data-tooltip]{position:relative}.pico [data-tooltip]:not(a,button,input,[role=button]){cursor:help;border-bottom:1px dotted;text-decoration:none}.pico [data-tooltip]:after,.pico [data-tooltip]:before,.pico [data-tooltip][data-placement=top]:after,.pico [data-tooltip][data-placement=top]:before{z-index:99;border-radius:var(--pico-border-radius);background:var(--pico-tooltip-background-color);content:attr(data-tooltip);color:var(--pico-tooltip-color);font-style:normal;font-weight:var(--pico-font-weight);text-overflow:ellipsis;white-space:nowrap;opacity:0;pointer-events:none;padding:.25rem .5rem;font-size:.875rem;text-decoration:none;display:block;position:absolute;bottom:100%;left:50%;overflow:hidden;transform:translate(-50%,-.25rem)}.pico [data-tooltip]:after,.pico [data-tooltip][data-placement=top]:after{content:\"\";color:var(--pico-tooltip-background-color);background-color:#0000;border-top:.3rem solid;border-left:.3rem solid #0000;border-right:.3rem solid #0000;border-radius:0;padding:0;transform:translate(-50%)}.pico [data-tooltip][data-placement=bottom]:after,.pico [data-tooltip][data-placement=bottom]:before{top:100%;bottom:auto;transform:translate(-50%,.25rem)}.pico [data-tooltip][data-placement=bottom]:after{border:.3rem solid #0000;border-bottom-color:currentColor;transform:translate(-50%,-.3rem)}.pico [data-tooltip][data-placement=left]:after,.pico [data-tooltip][data-placement=left]:before{inset:50% 100% auto auto;transform:translate(-.25rem,-50%)}.pico [data-tooltip][data-placement=left]:after{border:.3rem solid #0000;border-left-color:currentColor;transform:translate(.3rem,-50%)}.pico [data-tooltip][data-placement=right]:after,.pico [data-tooltip][data-placement=right]:before{inset:50% auto auto 100%;transform:translate(.25rem,-50%)}.pico [data-tooltip][data-placement=right]:after{border:.3rem solid #0000;border-right-color:currentColor;transform:translate(-.3rem,-50%)}.pico [data-tooltip]:focus:after,.pico [data-tooltip]:focus:before,.pico [data-tooltip]:hover:after,.pico [data-tooltip]:hover:before{opacity:1}@media (hover:hover) and (pointer:fine){.pico [data-tooltip]:focus:after,.pico [data-tooltip]:focus:before,.pico [data-tooltip]:hover:after,.pico [data-tooltip]:hover:before{--pico-tooltip-slide-to:translate(-50%, -.25rem);opacity:0;animation-name:tooltip-slide;animation-duration:.2s;animation-fill-mode:forwards;transform:translate(-50%,.75rem)}.pico [data-tooltip]:focus:after,.pico [data-tooltip]:hover:after{--pico-tooltip-caret-slide-to:translate(-50%, 0rem);animation-name:tooltip-caret-slide;transform:translate(-50%,-.25rem)}.pico [data-tooltip][data-placement=bottom]:focus:after,.pico [data-tooltip][data-placement=bottom]:focus:before,.pico [data-tooltip][data-placement=bottom]:hover:after,.pico [data-tooltip][data-placement=bottom]:hover:before{--pico-tooltip-slide-to:translate(-50%, .25rem);animation-name:tooltip-slide;transform:translate(-50%,-.75rem)}.pico [data-tooltip][data-placement=bottom]:focus:after,.pico [data-tooltip][data-placement=bottom]:hover:after{--pico-tooltip-caret-slide-to:translate(-50%, -.3rem);animation-name:tooltip-caret-slide;transform:translate(-50%,-.5rem)}.pico [data-tooltip][data-placement=left]:focus:after,.pico [data-tooltip][data-placement=left]:focus:before,.pico [data-tooltip][data-placement=left]:hover:after,.pico [data-tooltip][data-placement=left]:hover:before{--pico-tooltip-slide-to:translate(-.25rem, -50%);animation-name:tooltip-slide;transform:translate(.75rem,-50%)}.pico [data-tooltip][data-placement=left]:focus:after,.pico [data-tooltip][data-placement=left]:hover:after{--pico-tooltip-caret-slide-to:translate(.3rem, -50%);animation-name:tooltip-caret-slide;transform:translate(.05rem,-50%)}.pico [data-tooltip][data-placement=right]:focus:after,.pico [data-tooltip][data-placement=right]:focus:before,.pico [data-tooltip][data-placement=right]:hover:after,.pico [data-tooltip][data-placement=right]:hover:before{--pico-tooltip-slide-to:translate(.25rem, -50%);animation-name:tooltip-slide;transform:translate(-.75rem,-50%)}.pico [data-tooltip][data-placement=right]:focus:after,.pico [data-tooltip][data-placement=right]:hover:after{--pico-tooltip-caret-slide-to:translate(-.3rem, -50%);animation-name:tooltip-caret-slide;transform:translate(-.05rem,-50%)}}@keyframes tooltip-slide{to{transform:var(--pico-tooltip-slide-to);opacity:1}}@keyframes tooltip-caret-slide{50%{opacity:0}to{transform:var(--pico-tooltip-caret-slide-to);opacity:1}}.pico [aria-controls]{cursor:pointer}.pico [aria-disabled=true],.pico [disabled]{cursor:not-allowed}.pico [aria-hidden=false][hidden]{display:initial}.pico [aria-hidden=false][hidden]:not(:focus){clip:rect(0,0,0,0);position:absolute}.pico [tabindex],.pico a,.pico area,.pico button,.pico input,.pico label,.pico select,.pico summary,.pico textarea{-ms-touch-action:manipulation}.pico [dir=rtl]{direction:rtl}@media (prefers-reduced-motion:reduce){.pico :not([aria-busy=true]),.pico :not([aria-busy=true]):after,.pico :not([aria-busy=true]):before{background-attachment:initial!important;scroll-behavior:auto!important;transition-duration:0s!important;transition-delay:0s!important;animation-duration:1ms!important;animation-iteration-count:1!important;animation-delay:-1ms!important}}}@layer joy{:root,:host{color-scheme:light;--joy-font-sans:system-ui, -apple-system, \"Segoe UI\", \"PingFang SC\", \"Hiragino Sans GB\", \"Microsoft YaHei\", sans-serif;--joy-font-mono:ui-monospace, \"SF Mono\", SFMono-Regular, Menlo, Consolas, monospace;--joy-text-xs:12px;--joy-text-xs-leading:1.4;--joy-text-xs-weight:400;--joy-text-sm:13px;--joy-text-sm-leading:1.5;--joy-text-sm-weight:400;--joy-text-md:14px;--joy-text-md-leading:1.6;--joy-text-md-weight:400;--joy-title-sm:13px;--joy-title-sm-leading:1.4;--joy-title-sm-weight:600;--joy-title:16px;--joy-title-leading:1.35;--joy-title-weight:600;--joy-title-tracking:-.005em;--joy-title-lg:20px;--joy-title-lg-leading:1.3;--joy-title-lg-weight:600;--joy-title-lg-tracking:-.01em;--joy-code:12.5px;--joy-code-leading:1.5;--joy-code-weight:400;--joy-space-0_5:2px;--joy-space-1:4px;--joy-space-1_5:6px;--joy-space-2:8px;--joy-space-3:12px;--joy-space-4:16px;--joy-space-5:20px;--joy-space-6:24px;--joy-space-8:32px;--joy-space-10:40px;--joy-space-12:48px;--joy-radius-sm:4px;--joy-radius:6px;--joy-radius-lg:8px;--joy-radius-xl:12px;--joy-radius-full:999px;--joy-control-sm:24px;--joy-control:30px;--joy-control-lg:36px;--joy-row:30px;--joy-header:48px;--joy-input-font:13px;--joy-icon:16px;--joy-sidebar:240px;--joy-page-max:1280px;--joy-page-narrow-max:960px;--joy-page-gutter:24px;--joy-reading-max:780px;--joy-stream-max:1080px;--joy-duration-fast:.12s;--joy-duration:.18s;--joy-ease:cubic-bezier(.2, 0, 0, 1);--joy-bg:#fff;--joy-bg-subtle:#f7f7f8;--joy-surface:#fff;--joy-hover:#f0f0f3;--joy-selected:#e9e9ee;--joy-border:#e7e7ea;--joy-border-strong:#dcdde1;--joy-fg:#1b1c1f;--joy-fg-secondary:#3c3d42;--joy-muted:#676b72;--joy-faint:#9a9da3;--joy-accent:#5e6ad2;--joy-accent-hover:#5059c0;--joy-on-accent:#fff;--joy-accent-text:#4a55c5;--joy-accent-soft:#5e6ad21a;--joy-focus:#5e6ad2;--joy-ok:#2f9e6a;--joy-ok-text:#1d7a4e;--joy-ok-soft:#2f9e6a1f;--joy-warn:#e0a100;--joy-warn-text:#8f6000;--joy-warn-soft:#e0a10024;--joy-err:#c53b3b;--joy-err-text:#b42f2f;--joy-err-soft:#c53b3b1a;--joy-err-fill:#c53b3b;--joy-on-err:#fff;--joy-info:#4a8fe7;--joy-idle:#c4c6cc;--joy-code-bg:#f7f7f8;--joy-code-inline-bg:#eef0f3;--joy-overlay:#0f101166;--joy-shadow-sm:0 1px 2px #0000000a;--joy-shadow-card:0 1px 2px #0f10110a, 0 2px 8px #0f10110d;--joy-shadow-popover:0 0 0 1px #e7e7ea, 0 8px 24px #00000014;--joy-shadow-dialog:0 0 0 1px #e7e7ea, 0 16px 48px #00000024}@media (prefers-color-scheme:dark){:root:not([data-theme=light]):not(.light),:host(:not([data-theme=light])){color-scheme:dark;--joy-bg:#0f1011;--joy-bg-subtle:#131416;--joy-surface:#17181b;--joy-hover:#1c1d21;--joy-selected:#222327;--joy-border:#232428;--joy-border-strong:#2e2f34;--joy-fg:#eeeff1;--joy-fg-secondary:#c9cbd0;--joy-muted:#8a8f98;--joy-faint:#5e626a;--joy-accent:#5e6ad2;--joy-accent-hover:#535fc9;--joy-on-accent:#fff;--joy-accent-text:#9aa2f5;--joy-accent-soft:#7c85e629;--joy-focus:#7c85e6;--joy-ok:#4cb782;--joy-ok-text:#5fcf94;--joy-ok-soft:#4cb78229;--joy-warn:#f2c94c;--joy-warn-text:#f2c94c;--joy-warn-soft:#f2c94c24;--joy-err:#ef6b6b;--joy-err-text:#f28b8b;--joy-err-soft:#ef6b6b24;--joy-err-fill:#c94848;--joy-on-err:#fff;--joy-info:#5b9bf0;--joy-idle:#3f4147;--joy-code-bg:#141518;--joy-code-inline-bg:#22232a;--joy-overlay:#0009;--joy-shadow-sm:none;--joy-shadow-card:none;--joy-shadow-popover:0 0 0 1px #2e2f34, 0 8px 24px #00000080;--joy-shadow-dialog:0 0 0 1px #2e2f34, 0 16px 48px #0009}}[data-theme=light],.light,:host([data-theme=light]){color-scheme:light;--joy-bg:#fff;--joy-bg-subtle:#f7f7f8;--joy-surface:#fff;--joy-hover:#f0f0f3;--joy-selected:#e9e9ee;--joy-border:#e7e7ea;--joy-border-strong:#dcdde1;--joy-fg:#1b1c1f;--joy-fg-secondary:#3c3d42;--joy-muted:#676b72;--joy-faint:#9a9da3;--joy-accent:#5e6ad2;--joy-accent-hover:#5059c0;--joy-on-accent:#fff;--joy-accent-text:#4a55c5;--joy-accent-soft:#5e6ad21a;--joy-focus:#5e6ad2;--joy-ok:#2f9e6a;--joy-ok-text:#1d7a4e;--joy-ok-soft:#2f9e6a1f;--joy-warn:#e0a100;--joy-warn-text:#8f6000;--joy-warn-soft:#e0a10024;--joy-err:#c53b3b;--joy-err-text:#b42f2f;--joy-err-soft:#c53b3b1a;--joy-err-fill:#c53b3b;--joy-on-err:#fff;--joy-info:#4a8fe7;--joy-idle:#c4c6cc;--joy-code-bg:#f7f7f8;--joy-code-inline-bg:#eef0f3;--joy-overlay:#0f101166;--joy-shadow-sm:0 1px 2px #0000000a;--joy-shadow-card:0 1px 2px #0f10110a, 0 2px 8px #0f10110d;--joy-shadow-popover:0 0 0 1px #e7e7ea, 0 8px 24px #00000014;--joy-shadow-dialog:0 0 0 1px #e7e7ea, 0 16px 48px #00000024}[data-theme=dark],.dark,:host([data-theme=dark]){color-scheme:dark;--joy-bg:#0f1011;--joy-bg-subtle:#131416;--joy-surface:#17181b;--joy-hover:#1c1d21;--joy-selected:#222327;--joy-border:#232428;--joy-border-strong:#2e2f34;--joy-fg:#eeeff1;--joy-fg-secondary:#c9cbd0;--joy-muted:#8a8f98;--joy-faint:#5e626a;--joy-accent:#5e6ad2;--joy-accent-hover:#535fc9;--joy-on-accent:#fff;--joy-accent-text:#9aa2f5;--joy-accent-soft:#7c85e629;--joy-focus:#7c85e6;--joy-ok:#4cb782;--joy-ok-text:#5fcf94;--joy-ok-soft:#4cb78229;--joy-warn:#f2c94c;--joy-warn-text:#f2c94c;--joy-warn-soft:#f2c94c24;--joy-err:#ef6b6b;--joy-err-text:#f28b8b;--joy-err-soft:#ef6b6b24;--joy-err-fill:#c94848;--joy-on-err:#fff;--joy-info:#5b9bf0;--joy-idle:#3f4147;--joy-code-bg:#141518;--joy-code-inline-bg:#22232a;--joy-overlay:#0009;--joy-shadow-sm:none;--joy-shadow-card:none;--joy-shadow-popover:0 0 0 1px #2e2f34, 0 8px 24px #00000080;--joy-shadow-dialog:0 0 0 1px #2e2f34, 0 16px 48px #0009}@media (pointer:coarse){:root,:host{--joy-control-sm:36px;--joy-control:44px;--joy-control-lg:48px;--joy-row:44px;--joy-input-font:16px;--joy-page-gutter:16px}}[data-pointer=coarse],:host([data-pointer=coarse]){--joy-control-sm:36px;--joy-control:44px;--joy-control-lg:48px;--joy-row:44px;--joy-input-font:16px;--joy-page-gutter:16px}:root,:host{--joy-text-sm:14px;--joy-text-md:15px;--joy-title-sm:14px;--joy-input-font:14px}@media (pointer:coarse){:root,:host{--joy-input-font:16px}}[data-pointer=coarse],:host([data-pointer=coarse]){--joy-input-font:16px}:root,:host,[data-theme],.light,.dark{--pico-font-family:var(--joy-font-sans);--pico-font-family-monospace:var(--joy-font-mono);--pico-border-radius:var(--joy-radius);--pico-background-color:var(--joy-bg);--pico-color:var(--joy-fg);--pico-muted-color:var(--joy-muted);--pico-muted-border-color:var(--joy-border);--pico-border-color:var(--joy-border);--pico-h1-color:var(--joy-fg);--pico-h2-color:var(--joy-fg);--pico-h3-color:var(--joy-fg);--pico-h4-color:var(--joy-fg);--pico-h5-color:var(--joy-fg);--pico-h6-color:var(--joy-fg);--pico-primary:var(--joy-accent-text);--pico-primary-background:var(--joy-accent);--pico-primary-border:var(--joy-accent);--pico-primary-underline:color-mix(in srgb, var(--joy-accent-text) 50%, transparent);--pico-primary-hover:var(--joy-accent-text);--pico-primary-hover-background:var(--joy-accent-hover);--pico-primary-hover-border:var(--joy-accent-hover);--pico-primary-hover-underline:var(--joy-accent-text);--pico-primary-focus:var(--joy-accent-soft);--pico-primary-inverse:var(--joy-on-accent);--pico-secondary:var(--joy-fg-secondary);--pico-secondary-background:var(--joy-surface);--pico-secondary-border:var(--joy-border-strong);--pico-secondary-underline:color-mix(in srgb, var(--joy-fg-secondary) 50%, transparent);--pico-secondary-hover:var(--joy-fg);--pico-secondary-hover-background:var(--joy-hover);--pico-secondary-hover-border:var(--joy-border-strong);--pico-secondary-hover-underline:var(--joy-fg);--pico-secondary-focus:var(--joy-accent-soft);--pico-secondary-inverse:var(--joy-fg);--pico-contrast:var(--joy-fg);--pico-contrast-background:var(--joy-fg);--pico-contrast-border:var(--joy-fg);--pico-contrast-inverse:var(--joy-bg);--pico-contrast-hover:var(--joy-fg);--pico-contrast-hover-background:var(--joy-fg-secondary);--pico-contrast-hover-border:var(--joy-fg-secondary);--pico-contrast-focus:var(--joy-accent-soft);--pico-form-element-background-color:var(--joy-surface);--pico-form-element-selected-background-color:var(--joy-selected);--pico-form-element-border-color:var(--joy-border-strong);--pico-form-element-color:var(--joy-fg);--pico-form-element-placeholder-color:var(--joy-faint);--pico-form-element-active-background-color:var(--joy-surface);--pico-form-element-active-border-color:var(--joy-accent);--pico-form-element-focus-color:var(--joy-accent-soft);--pico-form-element-invalid-border-color:var(--joy-err);--pico-form-element-invalid-active-border-color:var(--joy-err);--pico-form-element-invalid-focus-color:var(--joy-err-soft);--pico-form-element-valid-border-color:var(--joy-ok);--pico-form-element-valid-active-border-color:var(--joy-ok);--pico-form-element-valid-focus-color:var(--joy-ok-soft);--pico-switch-background-color:var(--joy-border-strong);--pico-switch-checked-background-color:var(--joy-accent);--pico-switch-color:#fff;--pico-range-border-color:var(--joy-border-strong);--pico-range-active-border-color:var(--joy-accent);--pico-range-thumb-color:var(--joy-accent);--pico-range-thumb-border-color:var(--joy-accent);--pico-range-thumb-active-color:var(--joy-accent-hover);--pico-progress-background-color:var(--joy-hover);--pico-progress-color:var(--joy-accent);--pico-card-background-color:var(--joy-surface);--pico-card-border-color:var(--joy-border);--pico-dropdown-background-color:var(--joy-surface);--pico-dropdown-border-color:var(--joy-border);--pico-dropdown-color:var(--joy-fg);--pico-dropdown-hover-background-color:var(--joy-hover);--pico-dropdown-box-shadow:var(--joy-shadow-popover);--pico-table-border-color:var(--joy-border);--pico-table-row-stripped-background-color:var(--joy-bg-subtle);--pico-modal-overlay-background-color:var(--joy-overlay);--pico-text-selection-color:var(--joy-accent-soft);--pico-tooltip-background-color:var(--joy-fg);--pico-tooltip-color:var(--joy-bg);--pico-mark-background-color:var(--joy-warn-soft);--pico-mark-color:var(--joy-fg);--pico-ins-color:var(--joy-ok-text);--pico-del-color:var(--joy-err-text);--pico-blockquote-border-color:var(--joy-border-strong);--pico-code-background-color:var(--joy-code-inline-bg);--pico-code-color:var(--joy-fg);--pico-box-shadow:var(--joy-shadow-sm)}:root,:host{--pico-font-size:var(--joy-text-sm);--pico-line-height:var(--joy-text-sm-leading);--pico-form-element-spacing-horizontal:var(--joy-space-2)}h1{--pico-font-size:var(--joy-title-lg)}h2{--pico-font-size:var(--joy-title)}h3,h4,h5,h6{--pico-font-size:var(--joy-title-sm)}input:not([type=checkbox],[type=radio],[type=range],[type=file]),select:not([multiple],[size]){height:var(--joy-control);font-size:var(--joy-input-font);padding-block:0}textarea{padding-block:var(--joy-space-1_5);font-size:var(--joy-input-font)}button,[type=submit],[type=button],[type=reset],[role=button]{justify-content:center;align-items:center;gap:var(--joy-space-1_5);height:var(--joy-control);padding:0 var(--joy-space-3);font-size:var(--joy-text-sm);font-weight:500;line-height:1;display:inline-flex}th,td{padding:var(--joy-space-1_5) var(--joy-space-3)}:host{font-family:var(--joy-font-sans);font-size:var(--joy-text-sm);background:0 0;display:block}.pico{font-size:var(--joy-text-sm);color:var(--joy-fg);background:0 0}.pico input,.pico select,.pico textarea{margin-bottom:0}.panel{box-sizing:border-box;max-width:var(--joy-page-max);padding:var(--joy-space-4) var(--joy-page-gutter);margin-inline:auto}.section{margin-bottom:var(--joy-space-8)}.section:last-child{margin-bottom:0}.section-head{justify-content:space-between;align-items:center;gap:var(--joy-space-2);margin:0 0 var(--joy-space-3);padding:0 0 var(--joy-space-2);border-bottom:1px solid var(--joy-border);flex-wrap:wrap;display:flex}.pico .section-title{font-size:var(--joy-title-sm);font-weight:var(--joy-title-sm-weight);margin:0}.section-actions{align-items:center;gap:var(--joy-space-2);flex-wrap:wrap;display:flex}.head-note{align-items:center;gap:var(--joy-space-1_5);color:var(--joy-muted);font-size:var(--joy-text-xs);font-variant-numeric:tabular-nums;display:inline-flex}.pico button{white-space:nowrap;cursor:pointer;width:auto;transition:background-color var(--joy-duration-fast) var(--joy-ease), border-color var(--joy-duration-fast) var(--joy-ease), color var(--joy-duration-fast) var(--joy-ease);margin:0}.pico button:focus-visible,.pico input:focus-visible,.pico select:focus-visible,.pico textarea:focus-visible{outline:2px solid var(--joy-focus);outline-offset:1px}.pico .btn-inline{height:var(--joy-control-sm);padding:0 var(--joy-space-2);font-size:var(--joy-text-xs)}.pico .btn-danger{border-color:var(--joy-err);color:var(--joy-err);background:0 0}.pico .btn-danger:hover,.pico .btn-danger:focus-visible{background:var(--joy-err-fill);border-color:var(--joy-err-fill);color:var(--joy-on-err)}.pico .add-line{height:var(--joy-control-sm);padding:0 var(--joy-space-2);font-size:var(--joy-text-xs);border:1px dashed var(--joy-border-strong);color:var(--joy-accent-text);background:0 0;align-self:flex-start}.pico .add-line:hover{border-color:var(--joy-accent);background:var(--joy-hover)}.row{align-items:center;gap:var(--joy-space-2);flex-wrap:wrap;display:flex}.spacer{flex:1}.mono{font-family:var(--joy-font-mono)}.muted{color:var(--joy-muted)}.tiny{font-size:var(--joy-text-xs)}.hint{color:var(--joy-muted);font-weight:400;font-size:var(--joy-text-xs);margin-left:var(--joy-space-1_5)}.notice{padding:var(--joy-space-2) var(--joy-space-3);border:1px solid var(--joy-border-strong);border-radius:var(--joy-radius);background:var(--joy-bg-subtle);color:var(--joy-fg-secondary);font-size:var(--joy-text-sm);line-height:var(--joy-text-sm-leading)}.notice-ok{border-color:var(--joy-ok);background:var(--joy-ok-soft);color:var(--joy-ok-text)}.notice-warn{border-color:var(--joy-warn);background:var(--joy-warn-soft);color:var(--joy-warn-text)}.notice-err{border-color:var(--joy-err);background:var(--joy-err-soft);color:var(--joy-err-text)}.pico .notice code{margin-top:var(--joy-space-1);font-family:var(--joy-font-mono);font-size:var(--joy-text-xs);color:inherit;word-break:break-all;background:0 0;padding:0;display:block}.spinner{width:var(--joy-icon);height:var(--joy-icon);border:2px solid var(--joy-border-strong);border-top-color:var(--joy-accent);border-radius:var(--joy-radius-full);vertical-align:-2px;animation:.6s linear infinite spin;display:inline-block}@keyframes spin{to{transform:rotate(360deg)}}.badge{padding:0 var(--joy-space-1_5);border-radius:var(--joy-radius-sm);font-size:var(--joy-text-xs);font-weight:500;line-height:var(--joy-text-xs-leading);border:1px solid var(--joy-border-strong);color:var(--joy-muted);white-space:nowrap;align-items:center;display:inline-flex}.badge-ok,.badge-warn{border-color:#0000}.badge-ok{background:var(--joy-ok-soft);color:var(--joy-ok-text)}.badge-warn{background:var(--joy-warn-soft);color:var(--joy-warn-text)}.badge.mono{font-family:var(--joy-font-mono)}.lookup-form{gap:var(--joy-space-3);flex-wrap:wrap;align-items:flex-end;display:flex}.lf-field{gap:var(--joy-space-1);flex-direction:column;min-width:0;display:flex}.pico .lf-field>label{font-size:var(--joy-text-xs);color:var(--joy-muted);margin:0}.lf-domain{flex:18rem}.lf-type{flex:0 0 7rem}.pico .lookup-form input[type=text],.pico .lookup-form select{font-family:var(--joy-font-mono)}.table-wrap{overflow-x:auto}.pico table.answers{width:100%;font-size:var(--joy-text-sm);margin:0}.pico table.answers th{padding:var(--joy-space-1_5) var(--joy-space-3);font-size:var(--joy-text-xs);color:var(--joy-muted);border-bottom:1px solid var(--joy-border);background:0 0;font-weight:500}.pico table.answers td{padding:var(--joy-space-1_5) var(--joy-space-3);font-family:var(--joy-font-mono);font-size:var(--joy-code);word-break:break-all;vertical-align:top;border-bottom:1px solid var(--joy-border)}.pico table.answers tbody tr{height:var(--joy-row);transition:background-color var(--joy-duration-fast) var(--joy-ease)}.pico table.answers tbody tr:hover{background:var(--joy-hover)}.pico table.answers .num{text-align:right;font-variant-numeric:tabular-nums}.ro-grid{gap:var(--joy-space-1_5) var(--joy-space-6);font-size:var(--joy-text-sm);flex-wrap:wrap;display:flex}.ro-grid .k{color:var(--joy-muted);margin-right:var(--joy-space-1_5)}.ro-grid .v{font-family:var(--joy-font-mono);font-variant-numeric:tabular-nums}.master-detail{gap:var(--joy-space-4);grid-template-columns:minmax(190px,260px) 1fr;align-items:start;display:grid}.master{border:1px solid var(--joy-border);border-radius:var(--joy-radius-lg);background:var(--joy-surface);flex-direction:column;display:flex}.master-head{padding:var(--joy-space-2) var(--joy-space-3);font-size:var(--joy-text-xs);color:var(--joy-muted);border-bottom:1px solid var(--joy-border)}.pico .r-list{padding:var(--joy-space-1);max-height:26rem;margin:0;list-style:none;overflow-y:auto}.pico .r-row{margin:0 0 var(--joy-space-0_5);padding:0;list-style:none}.pico .r-row.dragging{opacity:.4}.pico .r-row.dragover{box-shadow:inset 0 2px 0 var(--joy-accent)}.pico .r-item{width:100%;min-height:var(--joy-row);align-items:center;gap:var(--joy-space-1_5);height:auto;padding:var(--joy-space-1) var(--joy-space-2);border-radius:var(--joy-radius);color:var(--joy-fg);text-align:left;cursor:pointer;box-shadow:none;transition:background-color var(--joy-duration-fast) var(--joy-ease), border-color var(--joy-duration-fast) var(--joy-ease);background:0 0;border:1px solid #0000;margin:0;font-weight:400;display:flex}.pico .r-item:hover{background:var(--joy-hover);color:var(--joy-fg);border-color:#0000}.pico .r-item[aria-current=true]{background:var(--joy-selected);color:var(--joy-fg);border-color:#0000;font-weight:500}.r-handle{cursor:grab;color:var(--joy-muted);user-select:none;flex-shrink:0}.r-idx{font-family:var(--joy-font-mono);font-size:var(--joy-text-xs);font-variant-numeric:tabular-nums;color:var(--joy-muted);text-align:right;flex-shrink:0;width:1.1rem}.r-label{min-width:0;font-size:var(--joy-text-sm);text-overflow:ellipsis;white-space:nowrap;flex:1;overflow:hidden}.r-label.unnamed{color:var(--joy-muted);font-style:italic}.master-foot{gap:var(--joy-space-1_5);padding:var(--joy-space-2);border-top:1px solid var(--joy-border);align-items:center;display:flex}.add-wrap{position:relative}.add-menu{bottom:calc(100% + var(--joy-space-1));z-index:20;background:var(--joy-surface);border-radius:var(--joy-radius-lg);padding:var(--joy-space-1);min-width:9.5rem;box-shadow:var(--joy-shadow-popover);position:absolute;left:0}.pico .add-menu button{width:100%;height:var(--joy-row);text-align:left;color:var(--joy-fg);padding:0 var(--joy-space-2);font-size:var(--joy-text-sm);border-radius:var(--joy-radius-sm);background:0 0;border:none;justify-content:flex-start;font-weight:400;display:flex}.pico .add-menu button:hover,.pico .add-menu button:focus-visible{background:var(--joy-hover);color:var(--joy-fg)}.detail{border:1px solid var(--joy-border);border-radius:var(--joy-radius-lg);background:var(--joy-surface);padding:var(--joy-space-3);min-width:0}.detail-head{align-items:center;gap:var(--joy-space-2);margin-bottom:var(--joy-space-3);padding-bottom:var(--joy-space-2);border-bottom:1px solid var(--joy-border);display:flex}.detail-name{font-size:var(--joy-title-sm);font-weight:var(--joy-title-sm-weight)}.pico .back-btn{display:none}.field{margin-bottom:var(--joy-space-3)}.pico fieldset.field{margin:0 0 var(--joy-space-3);border:0;min-width:0;padding:0}.pico .field>label,.pico fieldset.field>legend{margin-bottom:var(--joy-space-1);color:var(--joy-muted);font-size:var(--joy-text-xs);padding:0;font-weight:400;display:block}.pico .field input[type=text],.pico .field textarea,.pico .field select{font-family:var(--joy-font-mono)}.field-row{gap:var(--joy-space-4);flex-wrap:wrap;display:flex}.field-row>.field{flex:14rem;min-width:0}.pico .check-line{align-items:center;gap:var(--joy-space-1_5);font-size:var(--joy-text-sm);color:var(--joy-fg);cursor:pointer;margin:0;display:flex}.pico .check-line input[type=checkbox]{width:1.25em;height:1.25em;accent-color:var(--joy-accent);flex-shrink:0;margin:0}.row-list{gap:var(--joy-space-1_5);flex-direction:column;display:flex}.line-row{align-items:center;gap:var(--joy-space-1_5);display:flex}.pico .line-row input{flex:1;min-width:0}.line-row.dragging{opacity:.4}.line-row.dragover{box-shadow:inset 0 2px 0 var(--joy-accent)}.arrows{gap:var(--joy-space-1);display:inline-flex}.lr-handle{cursor:grab;color:var(--joy-muted);user-select:none;text-align:center;flex-shrink:0;width:.9rem}.kv-row{gap:var(--joy-space-1_5);align-items:center;display:flex}.pico .kv-row input.k{flex:0 0 35%;min-width:5rem}.pico .kv-row input.v{flex:1;min-width:0}.qtype-grid{gap:var(--joy-space-1);flex-wrap:wrap;display:flex}.pico .qtype-chip{height:var(--joy-control-sm);padding:0 var(--joy-space-2);border:1px solid var(--joy-border-strong);border-radius:var(--joy-radius);background:var(--joy-surface);font-family:var(--joy-font-mono);font-size:var(--joy-text-xs);color:var(--joy-fg-secondary);cursor:pointer;user-select:none;transition:background-color var(--joy-duration-fast) var(--joy-ease), border-color var(--joy-duration-fast) var(--joy-ease), color var(--joy-duration-fast) var(--joy-ease);align-items:center;margin:0;display:inline-flex;position:relative}.pico .qtype-chip:hover{background:var(--joy-hover);color:var(--joy-fg)}.pico .qtype-chip:focus-within{outline:2px solid var(--joy-focus);outline-offset:1px}.sr-only,.pico .qtype-chip input{clip:rect(0, 0, 0, 0);clip-path:inset(50%);white-space:nowrap;border:0;width:1px;height:1px;margin:-1px;padding:0;position:absolute;overflow:hidden}.pico .qtype-chip.on{background:var(--joy-accent);border-color:var(--joy-accent);color:var(--joy-on-accent)}.upstream-block{padding-top:var(--joy-space-2);margin-bottom:var(--joy-space-2);border-top:1px solid var(--joy-border)}.upstream-block .ub-head{margin-bottom:var(--joy-space-2);justify-content:space-between;align-items:center;display:flex}.upstream-block .ub-title{font-size:var(--joy-text-xs);color:var(--joy-muted);font-variant-numeric:tabular-nums}.pico details.adv{margin-top:var(--joy-space-3);border-top:1px solid var(--joy-border);padding-top:var(--joy-space-3)}.pico details.adv>summary{font-size:var(--joy-text-sm);color:var(--joy-accent-text);cursor:pointer;margin-bottom:var(--joy-space-2);font-weight:600}.pico details.adv>summary+*{margin-top:var(--joy-space-2)}.detail-actions{gap:var(--joy-space-2);margin-top:var(--joy-space-4);padding-top:var(--joy-space-3);border-top:1px solid var(--joy-border);flex-wrap:wrap;display:flex}.empty{align-items:center;gap:var(--joy-space-1);padding:var(--joy-space-8) var(--joy-space-4);color:var(--joy-muted);text-align:center;flex-direction:column;display:flex}.pico .empty p{margin:0}.empty-title{font-size:var(--joy-text-sm)}.empty-hint{font-size:var(--joy-text-xs)}.card-stats{gap:var(--joy-space-1_5) var(--joy-space-4);font-size:var(--joy-text-xs);font-variant-numeric:tabular-nums;margin-bottom:var(--joy-space-2);flex-wrap:wrap;display:flex}.card-stats .k{color:var(--joy-muted);margin-right:var(--joy-space-1)}.card-stats .v{font-family:var(--joy-font-mono);font-variant-numeric:tabular-nums}.card-answer{font-family:var(--joy-font-mono);font-size:var(--joy-code);font-variant-numeric:tabular-nums;word-break:break-all}.lookup-form.compact{gap:var(--joy-space-1_5);margin-bottom:var(--joy-space-2);align-items:center}.pico .lookup-form.compact input[type=text]{flex:7rem}.pico .lookup-form.compact select{flex:0 0 5.5rem}.key-prompt{max-width:26rem}.pico .key-prompt input{font-family:var(--joy-font-mono)}@media (width<=640px){.master-detail{grid-template-columns:1fr}.master-detail[data-view=detail] .master,.master-detail[data-view=list] .detail{display:none}.pico .back-btn{display:inline-flex}}@media (prefers-reduced-motion:reduce){*,:before,:after{transition:none!important;animation:none!important}}}", R = "dns.apiKey", z = class extends Error {
	constructor(e) {
		super(e === 403 ? "forbidden" : "unauthorized"), this.status = e, this.name = "AuthError";
	}
};
function re(e) {
	let t = function() {
		try {
			return localStorage.getItem("dns.apiKey") || "";
		} catch {
			return "";
		}
	}(), n = e.replace(/\/+$/, "");
	async function r(e, r) {
		let i = new Headers(r.headers);
		t && i.set("X-Api-Key", t);
		let a = await fetch(n + e, {
			...r,
			headers: i
		});
		if (a.status === 401 || a.status === 403) throw new z(a.status);
		let o = await a.text(), s = null;
		if (o) try {
			s = JSON.parse(o);
		} catch {
			s = { error: o.trim() };
		}
		return {
			status: a.status,
			data: s
		};
	}
	return {
		key: () => t,
		setKey(e) {
			t = e, function(e) {
				try {
					e ? localStorage.setItem(R, e) : localStorage.removeItem(R);
				} catch {}
			}(e);
		},
		get: (e) => r(e, { method: "GET" }),
		postJSON: (e, t) => r(e, {
			method: "POST",
			headers: { "Content-Type": "application/json" },
			body: JSON.stringify(t)
		})
	};
}
// node_modules/preact/hooks/dist/hooks.mjs
var B, V, H, ie = Object.is, U = 0, ae = [], W = [], G = e, K = G.__r, oe = G.diffed, q = G.__c, se = G.unmount;
function ce(e) {
	var t = B++;
	G.__h && G.__h(V, t, U || e), U = 0;
	var n = V.__H || (V.__H = {
		__: [],
		__h: []
	});
	return n.__[t] || (n.__[t] = {});
}
function J(e) {
	return U = 1, le(ct, e);
}
function le(e, t, n) {
	var r, i = ce(2);
	return i.t = e, i.__c || (i.__ = [n ? n(t) : ct(void 0, t), function(e) {
		var t = (i.__N || i.__)[0], n = i.t(t, e);
		ie(t, n) || (i.__N = [n, i.__[1]], i.__c.setState({}));
	}], i.__c = V, V.__f || (V.__f = !0, V.shouldComponentUpdate = (r = V.shouldComponentUpdate, function(e, t, n) {
		var i = this.__H;
		if (!i) return !0;
		var a = !1, o = this.props != e;
		if (i.__.some(function(e) {
			e.__N && (a = !0, ie(e.__[0], e.__N[0]) || (o = !0));
		}), r) {
			var s = r.call(this, e, t, n);
			return a ? s || o : s;
		}
		return !a || o;
	}))), i.__;
}
function ue(e, t) {
	var n = ce(3);
	!G.__s && st(n.__H, t) && (n.__P = !0, n.__ = e, n.u = t, V.__H.__h.push(n));
}
function de(e) {
	return U = 5, et(function() {
		return { current: e };
	}, []);
}
function et(e, t) {
	var n = ce(7);
	return st(n.__H, t) && (n.__ = e(), n.__H = t), n.__;
}
function Y(e, t) {
	return U = 8, et(function() {
		return e;
	}, t);
}
function tt(e) {
	for (var t, n = [], r = function() {
		try {
			X(t);
		} catch (r) {
			e ? G.__e(r, { __: (t = t.__P) && t.__v }) : (t.__c = function() {
				throw r;
			}, n.push(t));
		}
	}; t = W.shift();) r();
	W = n;
}
function nt() {
	var e;
	do
		for (tt(1); e = ae.shift();) {
			var t = e.__H;
			if (e.__P && t) try {
				t.__h.some(X), t.__h.some(ot), t.__h = [];
			} catch (n) {
				t.__h = [], G.__e(n, e.__v);
			}
		}
	while (W.length);
}
G.__k = tt, G.__r = function(e) {
	K && K(e);
	var t = e.__c, n = t.__H;
	n && (V == t ? t.__h = [] : (n.__h.some(X), n.__h.some(ot)), n.__h = [], n.__.some(function(e) {
		e.__N && (e.__ = e.__N), e.u = e.__N = void 0;
	})), V = t, B = 0;
}, G.diffed = function(e) {
	oe && oe(e);
	var t = e.__c;
	t && t.__H && (t.__H.__h.length && at(ae.push(t)), t.__H.__.some(function(e) {
		e.u && (e.__H = e.u);
	})), V = null;
}, G.__c = function(e, t) {
	t.some(function(e) {
		try {
			e.__h.some(X), e.__h = e.__h.filter(function(e) {
				return !e.__ || ot(e);
			});
		} catch (t) {
			e.__h = [function() {
				throw t;
			}];
		}
	}), q && q(e, t);
}, G.unmount = function(e) {
	se && se(e);
	var t, n, r = e.__c;
	r && r.__H && (r.__H.__.some(function(r) {
		try {
			if (r.__P && r.__c) {
				if (n === void 0) {
					for (n = e.__; n && (!n.__c || !n.__c.__P);) n = n.__;
					n &&= n.__c;
				}
				r.__P = n, at(W.push(r));
			} else X(r);
		} catch (e) {
			t = e;
		}
	}), r.__H = void 0, t && G.__e(t, r.__v));
};
var rt = typeof requestAnimationFrame == "function";
function it(e) {
	var t = function() {
		clearTimeout(n), rt && cancelAnimationFrame(r), setTimeout(e);
	}, n = setTimeout(t, 35), r = rt && requestAnimationFrame(t);
}
function at(e) {
	e != 1 && H == G.requestAnimationFrame || ((H = G.requestAnimationFrame) || it)(nt);
}
function X(e) {
	var t = e.__c;
	typeof t == "function" && (e.__c = void 0, t());
}
function ot(e) {
	e.__c = e.__();
}
function st(e, t) {
	return !e || e.length != t.length || t.some(function(t, n) {
		return !ie(t, e[n]);
	});
}
function ct(e, t) {
	return typeof t == "function" ? t(e) : t;
}
// src/dns.ts
var lt = {
	1: "A",
	2: "NS",
	5: "CNAME",
	6: "SOA",
	12: "PTR",
	15: "MX",
	16: "TXT",
	28: "AAAA",
	33: "SRV",
	257: "CAA"
}, ut = [
	"A",
	"AAAA",
	"CNAME",
	"MX",
	"TXT",
	"NS",
	"SOA",
	"PTR",
	"SRV",
	"CAA"
];
function dt(e, t) {
	switch (t) {
		case 1: return e.A || "";
		case 28: return e.AAAA || e.Aaaa || "";
		case 5: return e.Cname || e.Target || "";
		case 15: return (e.Preference == null ? "" : e.Preference + " ") + (e.Mx || "");
		case 16: return Array.isArray(e.Txt) ? e.Txt.join(" ") : e.Txt || "";
		case 2: return e.Ns || "";
		case 6: return [
			e.Ns,
			e.Mbox,
			"serial=" + (e.Serial || ""),
			"refresh=" + (e.Refresh || ""),
			"retry=" + (e.Retry || ""),
			"expire=" + (e.Expire || ""),
			"minttl=" + (e.Minttl || "")
		].filter(Boolean).join(" ");
		case 12: return e.Ptr || "";
		case 33: return `${e.Priority || 0} ${e.Weight || 0} ${e.Port || 0} ${e.Target || ""}`;
		case 257: return (e.Flag == null ? "" : e.Flag + " ") + (e.Tag ? e.Tag + " " : "") + (e.Value || "");
		default: try {
			return JSON.stringify(e);
		} catch {
			return String(e);
		}
	}
}
function en(e) {
	return (e && Array.isArray(e.Answer) ? e.Answer : []).map((e) => {
		let t = e.Hdr || {}, n = t.Rrtype || 0;
		return {
			name: t.Name || "",
			type: lt[n] || `TYPE${n}`,
			ttl: t.Ttl == null ? "" : String(t.Ttl),
			value: dt(e, n)
		};
	});
}
function tn(e) {
	if (e == null) return "";
	if (typeof e == "string") return e;
	if (typeof e == "object" && "message" in e && e.message) return String(e.message);
	try {
		return JSON.stringify(e);
	} catch {
		return String(e);
	}
}
// node_modules/preact/jsx-runtime/dist/jsxRuntime.mjs
var nn = Symbol.for("pv"), rn = 0;
function Z(t, n, r, i, a, o) {
	n ||= {};
	var s, c, l = n;
	if ("ref" in l && typeof t != "function") for (c in l = {}, n) c == "ref" ? s = n[c] : l[c] = n[c];
	var u = {
		type: t,
		props: l,
		key: r,
		ref: s,
		__k: null,
		__: null,
		__b: 0,
		__e: null,
		__c: null,
		constructor: nn,
		__v: --rn,
		__i: -1,
		__u: 0
	};
	return (a || o) && (u.__source = a, u.__self = o), e.vnode && e.vnode(u), u;
}
// src/ui.tsx
function an({ label: e }) {
	return /* @__PURE__ */ Z("span", {
		class: "row",
		children: [
			/* @__PURE__ */ Z("span", { class: "spinner" }),
			" ",
			e ? /* @__PURE__ */ Z("span", {
				class: "muted tiny",
				children: e
			}) : null
		]
	});
}
function Q({ title: e, detail: t }) {
	return /* @__PURE__ */ Z("div", {
		class: "notice notice-err",
		children: [/* @__PURE__ */ Z("strong", { children: e }), t ? /* @__PURE__ */ Z("code", { children: t }) : null]
	});
}
function on({ text: e }) {
	return /* @__PURE__ */ Z("div", {
		class: "notice notice-ok",
		children: e
	});
}
function sn({ title: e, hint: t }) {
	return /* @__PURE__ */ Z("div", {
		class: "empty",
		children: [/* @__PURE__ */ Z("p", {
			class: "empty-title",
			children: e
		}), t ? /* @__PURE__ */ Z("p", {
			class: "empty-hint",
			children: t
		}) : null]
	});
}
function cn({ api: e, onSubmit: t }) {
	let [n, r] = J(e.key());
	return /* @__PURE__ */ Z("form", {
		class: "key-prompt",
		onSubmit: (r) => {
			r.preventDefault(), e.setKey(n.trim()), t();
		},
		children: [
			/* @__PURE__ */ Z("div", {
				class: "notice notice-warn",
				style: "margin-bottom:.75rem",
				children: [/* @__PURE__ */ Z("strong", { children: "需要 API key" }), /* @__PURE__ */ Z("code", { children: "服务端配置了 api_key，请求需带 X-Api-Key。填入后会存在本浏览器。" })]
			}),
			/* @__PURE__ */ Z("div", {
				class: "field",
				children: [/* @__PURE__ */ Z("label", { children: "API key" }), /* @__PURE__ */ Z("input", {
					type: "password",
					value: n,
					autocomplete: "off",
					spellcheck: !1,
					onInput: (e) => r(e.target.value),
					placeholder: "config.yaml 里的 api_key"
				})]
			}),
			/* @__PURE__ */ Z("button", {
				type: "submit",
				children: "保存并重试"
			})
		]
	});
}
// src/Lookup.tsx
function ln({ api: e, onAuthRequired: t, compact: n }) {
	let [r, i] = J(""), [a, o] = J("A"), [s, c] = J(!1), [l, u] = J(null), [d, f] = J("");
	async function p(n) {
		n.preventDefault();
		let i = r.trim();
		if (i) {
			c(!0), f(""), u(null);
			try {
				let { status: t, data: n } = await e.get(`/query?question=${encodeURIComponent(i)}&type=${encodeURIComponent(a)}`);
				if (t !== 200) {
					f(`HTTP ${t}${n && n.error ? " — " + tn(n.error) : ""}`);
					return;
				}
				u({
					resolver: n?.resolver,
					queryError: n?.error ? tn(n.error) : void 0,
					rows: en(n?.answer)
				});
			} catch (e) {
				if (e instanceof z) {
					t();
					return;
				}
				f(e instanceof Error ? e.message : String(e));
			} finally {
				c(!1);
			}
		}
	}
	let m = ut.map((e) => /* @__PURE__ */ Z("option", {
		value: e,
		children: e
	}, e));
	return n ? /* @__PURE__ */ Z("div", { children: [
		/* @__PURE__ */ Z("form", {
			class: "lookup-form compact",
			onSubmit: p,
			children: [
				/* @__PURE__ */ Z("input", {
					type: "text",
					"aria-label": "域名",
					value: r,
					placeholder: "example.com",
					autocomplete: "off",
					spellcheck: !1,
					onInput: (e) => i(e.target.value)
				}),
				/* @__PURE__ */ Z("select", {
					"aria-label": "类型",
					value: a,
					onChange: (e) => o(e.target.value),
					children: m
				}),
				/* @__PURE__ */ Z("button", {
					type: "submit",
					class: "outline",
					disabled: s,
					children: "查询"
				})
			]
		}),
		s ? /* @__PURE__ */ Z(an, { label: "查询中…" }) : null,
		d ? /* @__PURE__ */ Z(Q, {
			title: "请求失败",
			detail: d
		}) : null,
		l ? /* @__PURE__ */ Z(un, {
			result: l,
			compact: !0
		}) : null
	] }) : /* @__PURE__ */ Z(y, { children: [/* @__PURE__ */ Z("section", {
		class: "section section-lookup",
		children: [/* @__PURE__ */ Z("div", {
			class: "section-head",
			children: /* @__PURE__ */ Z("h2", {
				class: "section-title",
				children: "查询"
			})
		}), /* @__PURE__ */ Z("form", {
			class: "lookup-form",
			onSubmit: p,
			children: [
				/* @__PURE__ */ Z("div", {
					class: "lf-field lf-domain",
					children: [/* @__PURE__ */ Z("label", {
						for: "lookup-domain",
						children: "域名"
					}), /* @__PURE__ */ Z("input", {
						id: "lookup-domain",
						type: "text",
						value: r,
						placeholder: "example.com",
						autocomplete: "off",
						spellcheck: !1,
						onInput: (e) => i(e.target.value)
					})]
				}),
				/* @__PURE__ */ Z("div", {
					class: "lf-field lf-type",
					children: [/* @__PURE__ */ Z("label", {
						for: "lookup-type",
						children: "类型"
					}), /* @__PURE__ */ Z("select", {
						id: "lookup-type",
						value: a,
						onChange: (e) => o(e.target.value),
						children: m
					})]
				}),
				/* @__PURE__ */ Z("button", {
					type: "submit",
					disabled: s,
					"aria-busy": s,
					children: "查询"
				})
			]
		})]
	}), s || d || l ? /* @__PURE__ */ Z("section", {
		class: "section section-result",
		children: [
			/* @__PURE__ */ Z("div", {
				class: "section-head",
				children: [/* @__PURE__ */ Z("h2", {
					class: "section-title",
					children: "结果"
				}), /* @__PURE__ */ Z("span", {
					class: "section-actions",
					children: [l?.resolver ? /* @__PURE__ */ Z("span", {
						class: "head-note",
						children: ["命中 ", /* @__PURE__ */ Z("span", {
							class: "badge mono",
							children: l.resolver
						})]
					}) : null, /* @__PURE__ */ Z("button", {
						type: "button",
						class: "secondary",
						disabled: s,
						onClick: function() {
							u(null), f("");
						},
						children: "清除"
					})]
				})]
			}),
			s ? /* @__PURE__ */ Z(an, { label: "查询中…" }) : null,
			d ? /* @__PURE__ */ Z(Q, {
				title: "请求失败",
				detail: d
			}) : null,
			l ? /* @__PURE__ */ Z(un, {
				result: l,
				compact: !1
			}) : null
		]
	}) : null] });
}
function un({ result: e, compact: t }) {
	return /* @__PURE__ */ Z("div", { children: [
		t && e.resolver ? /* @__PURE__ */ Z("p", {
			class: "row tiny",
			style: "margin-bottom:.5rem",
			children: [/* @__PURE__ */ Z("span", {
				class: "muted",
				children: "Resolver"
			}), /* @__PURE__ */ Z("span", {
				class: "badge",
				children: e.resolver
			})]
		}) : null,
		e.queryError ? /* @__PURE__ */ Z(Q, {
			title: "解析失败",
			detail: e.queryError
		}) : null,
		!e.queryError && e.rows.length === 0 ? t ? /* @__PURE__ */ Z("p", {
			class: "muted tiny",
			children: "没有记录"
		}) : /* @__PURE__ */ Z(sn, {
			title: "没有记录",
			hint: "换个记录类型，或确认该域名确实有此类记录"
		}) : null,
		!e.queryError && e.rows.length > 0 ? t ? /* @__PURE__ */ Z("p", {
			class: "card-answer",
			children: e.rows.map((e) => e.value).filter(Boolean).join(", ")
		}) : /* @__PURE__ */ Z("div", {
			class: "table-wrap",
			children: /* @__PURE__ */ Z("table", {
				class: "answers",
				children: [/* @__PURE__ */ Z("thead", { children: /* @__PURE__ */ Z("tr", { children: [
					/* @__PURE__ */ Z("th", { children: "名称" }),
					/* @__PURE__ */ Z("th", { children: "类型" }),
					/* @__PURE__ */ Z("th", {
						class: "num",
						children: "TTL"
					}),
					/* @__PURE__ */ Z("th", { children: "值" })
				] }) }), /* @__PURE__ */ Z("tbody", { children: e.rows.map((e, t) => /* @__PURE__ */ Z("tr", { children: [
					/* @__PURE__ */ Z("td", {
						title: e.name,
						children: e.name
					}),
					/* @__PURE__ */ Z("td", { children: /* @__PURE__ */ Z("span", {
						class: "badge",
						children: e.type
					}) }),
					/* @__PURE__ */ Z("td", {
						class: "num muted",
						children: e.ttl
					}),
					/* @__PURE__ */ Z("td", { children: e.value })
				] }, t)) })]
			})
		}) : null
	] });
}
// src/resolvers.ts
var dn = [
	"forward",
	"forward-group",
	"preloader",
	"filter",
	"mock",
	"file"
], er = [
	"A",
	"AAAA",
	"CNAME",
	"MX",
	"TXT",
	"NS",
	"SOA",
	"PTR",
	"SRV",
	"CAA",
	"HTTPS"
], tr = [
	"forward",
	"forward-group",
	"preloader",
	"filter",
	"mock"
], nr = [
	"forward",
	"forward-group",
	"preloader"
];
function rr(e) {
	switch (e) {
		case "forward": return {
			name: "",
			type: "forward",
			url: "",
			rule: []
		};
		case "forward-group": return {
			name: "",
			type: "forward-group",
			rule: [],
			upstreams: [{ url: "" }]
		};
		case "preloader": return {
			name: "",
			type: "preloader",
			url: "",
			rule: []
		};
		case "filter": return {
			name: "",
			type: "filter",
			queryType: [],
			rule: []
		};
		case "mock": return {
			name: "",
			type: "mock",
			queryType: ["A"],
			rule: [],
			answer: ""
		};
		case "file": return {
			type: "file",
			fileType: "host",
			location: "",
			refreshInterval: "10m"
		};
		default: return { type: e };
	}
}
var $ = "__id";
function ir(e) {
	e.config && typeof e.config == "object" && (e.config = { ...e.config }, Array.isArray(e.config.serverIP) && (e.config.serverIP = e.config.serverIP.map((e) => (e || "").trim()).filter((e) => e !== ""), e.config.serverIP.length === 0 && delete e.config.serverIP), typeof e.config.timeout == "string" && e.config.timeout.trim() === "" && delete e.config.timeout, Object.keys(e.config).length === 0 && delete e.config);
}
function ar(e) {
	return e.map((e) => {
		let t = {};
		for (let n of Object.keys(e)) n !== "__id" && (t[n] = e[n]);
		return Array.isArray(t.rule) && (t.rule = t.rule.map((e) => (e == null ? "" : String(e)).trim()).filter((e) => e !== "")), ir(t), Array.isArray(t.upstreams) && (t.upstreams = t.upstreams.map((e) => {
			let t = { ...e };
			return ir(t), t;
		})), t.extraConfig && typeof t.extraConfig == "object" && Object.keys(t.extraConfig).length === 0 && delete t.extraConfig, t;
	});
}
// src/ResolverForm.tsx
var or = 0;
function sr(e) {
	let { resolver: t, onChange: n } = e, r = String(t.type || ""), [i, a] = J(-1), [o, s] = J(-1), [c, l] = J(() => function(e) {
		return !e.extraConfig || typeof e.extraConfig != "object" ? [] : Object.keys(e.extraConfig).map((t) => ({
			id: ++or,
			k: t,
			v: e.extraConfig[t]
		}));
	}(t)), [u, d] = J(!1), [f, p] = J({ kind: "" });
	async function m() {
		d(!0), p({ kind: "" });
		let t = await e.onClearCache();
		t && p(t), d(!1);
	}
	let h = (e, r) => {
		t[e] = r, n();
	}, g = (e, r) => {
		r === "" || r == null ? delete t[e] : t[e] = r, n();
	}, _ = (e) => {
		e.config && Object.keys(e.config).length === 0 && delete e.config;
	}, v = Array.isArray(t.rule) ? t.rule : [], b = () => {
		Array.isArray(t.rule) || (t.rule = []), t.rule.push(""), n();
	}, x = (e, r) => {
		Array.isArray(t.rule) && (t.rule[e] = r), n();
	}, S = (e) => {
		Array.isArray(t.rule) && t.rule.splice(e, 1), n();
	}, C = (e, r) => {
		if (!Array.isArray(t.rule)) return;
		let i = e + r;
		if (i < 0 || i >= t.rule.length) return;
		let a = t.rule[e];
		t.rule[e] = t.rule[i], t.rule[i] = a, n();
	}, ee = (e) => {
		if (i >= 0 && Array.isArray(t.rule) && i !== e) {
			let r = t.rule.splice(i, 1)[0];
			t.rule.splice(e, 0, r), n();
		}
		a(-1), s(-1);
	}, w = (e) => Array.isArray(t.queryType) && t.queryType.includes(e), T = (e) => {
		Array.isArray(t.queryType) || (t.queryType = []);
		let r = t.queryType.indexOf(e);
		r >= 0 ? t.queryType.splice(r, 1) : t.queryType.push(e), n();
	}, E = (e, t) => {
		e.config ||= {}, t === "" ? delete e.config.timeout : e.config.timeout = t, _(e), n();
	}, D = (e) => e.config && Array.isArray(e.config.serverIP) ? e.config.serverIP : [], O = (e) => {
		e.config ||= {}, Array.isArray(e.config.serverIP) || (e.config.serverIP = []), e.config.serverIP.push(""), n();
	}, k = (e, t, r) => {
		e.config && Array.isArray(e.config.serverIP) && (e.config.serverIP[t] = r), n();
	}, A = (e, t) => {
		e.config && Array.isArray(e.config.serverIP) && (e.config.serverIP.splice(t, 1), e.config.serverIP.length === 0 && delete e.config.serverIP, _(e)), n();
	}, j = Array.isArray(t.upstreams) ? t.upstreams : [], te = () => {
		Array.isArray(t.upstreams) || (t.upstreams = []), t.upstreams.push({ url: "" }), n();
	}, M = (e) => {
		Array.isArray(t.upstreams) && t.upstreams.splice(e, 1), n();
	}, N = (e) => {
		l(e);
		let r = {};
		e.forEach((e) => {
			e.k !== "" && (r[e.k] = e.v);
		}), Object.keys(r).length ? t.extraConfig = r : delete t.extraConfig, n();
	}, P = () => N([...c, {
		id: ++or,
		k: "",
		v: ""
	}]), F = (e, t) => N(c.map((n, r) => r === e ? {
		...n,
		k: t
	} : n)), ne = (e, t) => N(c.map((n, r) => r === e ? {
		...n,
		v: t
	} : n)), I = (e) => N(c.filter((t, n) => n !== e)), L = (() => {
		let e = /* @__PURE__ */ new Set(), t = /* @__PURE__ */ new Set();
		return c.forEach((n) => {
			n.k !== "" && (e.has(n.k) && t.add(n.k), e.add(n.k));
		}), [...t];
	})(), R = /* @__PURE__ */ Z("div", {
		class: "field-row",
		children: [/* @__PURE__ */ Z("div", {
			class: "field",
			children: [/* @__PURE__ */ Z("label", { children: ["nftset ", /* @__PURE__ */ Z("span", {
				class: "hint",
				children: "nftables set 名"
			})] }), /* @__PURE__ */ Z("input", {
				type: "text",
				value: t.nftset || "",
				placeholder: "corp4",
				onInput: (e) => g("nftset", e.target.value)
			})]
		}), /* @__PURE__ */ Z("div", {
			class: "field",
			children: [/* @__PURE__ */ Z("label", { children: "nftset_ttl" }), /* @__PURE__ */ Z("input", {
				type: "text",
				value: t.nftset_ttl || "",
				placeholder: "1h",
				onInput: (e) => g("nftset_ttl", e.target.value)
			})]
		})]
	});
	return /* @__PURE__ */ Z("div", { children: [
		/* @__PURE__ */ Z("div", {
			class: "detail-head",
			children: [
				/* @__PURE__ */ Z("button", {
					class: "secondary back-btn",
					onClick: e.onBack,
					children: "← 返回"
				}),
				/* @__PURE__ */ Z("span", {
					class: "detail-name",
					children: t.name || "(unnamed)"
				}),
				/* @__PURE__ */ Z("span", {
					class: "badge",
					children: r
				}),
				r === "preloader" ? /* @__PURE__ */ Z(y, { children: [/* @__PURE__ */ Z("span", { class: "spacer" }), /* @__PURE__ */ Z("button", {
					class: "secondary",
					disabled: !e.runningPreloader || u,
					onClick: () => void m(),
					children: "清空缓存"
				})] }) : null
			]
		}),
		r === "preloader" && !e.runningPreloader ? /* @__PURE__ */ Z("p", {
			class: "muted tiny",
			children: "有名字且已保存的 preloader 才能清空缓存。"
		}) : null,
		f.kind === "ok" || f.kind === "error" ? /* @__PURE__ */ Z("div", {
			class: "field",
			children: f.kind === "ok" ? /* @__PURE__ */ Z(on, { text: f.msg || "" }) : /* @__PURE__ */ Z(Q, {
				title: f.msg || "出错了",
				detail: f.detail
			})
		}) : null,
		r === "file" ? null : /* @__PURE__ */ Z("div", {
			class: "field",
			children: [/* @__PURE__ */ Z("label", { children: ["name ", /* @__PURE__ */ Z("span", {
				class: "hint",
				children: "可选标签"
			})] }), /* @__PURE__ */ Z("input", {
				type: "text",
				value: t.name || "",
				placeholder: "(unnamed)",
				onInput: (e) => h("name", e.target.value)
			})]
		}),
		nr.includes(r) ? /* @__PURE__ */ Z(y, { children: [/* @__PURE__ */ Z("div", {
			class: "field",
			children: [/* @__PURE__ */ Z("label", { children: ["ttl ", /* @__PURE__ */ Z("span", {
				class: "hint",
				children: "缓存时长，如 600s / 5m；留空用全局 ttl"
			})] }), /* @__PURE__ */ Z("input", {
				type: "text",
				value: t.ttl || "",
				placeholder: "(use global ttl)",
				onInput: (e) => g("ttl", e.target.value)
			})]
		}), /* @__PURE__ */ Z("div", {
			class: "field",
			children: /* @__PURE__ */ Z("label", {
				class: "check-line",
				children: [
					/* @__PURE__ */ Z("input", {
						type: "checkbox",
						checked: !!t["break-on-fail"],
						onChange: (e) => h("break-on-fail", e.target.checked)
					}),
					"break-on-fail ",
					/* @__PURE__ */ Z("span", {
						class: "hint",
						children: "失败即中断 resolver 链"
					})
				]
			})
		})] }) : null,
		r === "forward" || r === "preloader" ? /* @__PURE__ */ Z("div", {
			class: "field",
			children: [/* @__PURE__ */ Z("label", { children: ["url ", /* @__PURE__ */ Z("span", {
				class: "hint",
				children: "上游：IP、IP:port、https://…(DoH)、tls://…(DoT)"
			})] }), /* @__PURE__ */ Z("input", {
				type: "text",
				value: t.url || "",
				placeholder: "114.114.114.114",
				onInput: (e) => h("url", e.target.value)
			})]
		}) : null,
		r === "forward-group" ? /* @__PURE__ */ Z("div", {
			class: "field",
			children: [
				/* @__PURE__ */ Z("label", { children: ["upstreams ", /* @__PURE__ */ Z("span", {
					class: "hint",
					children: "并发竞速，最先成功者胜出"
				})] }),
				j.map((e, t) => /* @__PURE__ */ Z("div", {
					class: "upstream-block",
					children: [
						/* @__PURE__ */ Z("div", {
							class: "ub-head",
							children: [/* @__PURE__ */ Z("span", {
								class: "ub-title",
								children: ["upstream ", t + 1]
							}), /* @__PURE__ */ Z("button", {
								class: "btn-inline secondary",
								title: "移除 upstream",
								onClick: () => M(t),
								children: "✕"
							})]
						}),
						/* @__PURE__ */ Z("div", {
							class: "field",
							children: [/* @__PURE__ */ Z("label", { children: "url" }), /* @__PURE__ */ Z("input", {
								type: "text",
								value: e.url || "",
								placeholder: "https://dns.google/dns-query",
								onInput: (t) => {
									e.url = t.target.value, n();
								}
							})]
						}),
						/* @__PURE__ */ Z("div", {
							class: "field",
							children: [/* @__PURE__ */ Z("label", { children: "config.timeout" }), /* @__PURE__ */ Z("input", {
								type: "text",
								value: e.config && e.config.timeout || "",
								placeholder: "3s",
								onInput: (t) => E(e, t.target.value)
							})]
						}),
						/* @__PURE__ */ Z("div", {
							class: "field",
							style: "margin-bottom:0",
							children: [/* @__PURE__ */ Z("label", { children: ["config.serverIP ", /* @__PURE__ */ Z("span", {
								class: "hint",
								children: "bootstrap IP"
							})] }), /* @__PURE__ */ Z("div", {
								class: "row-list",
								children: [D(e).map((t, n) => /* @__PURE__ */ Z("div", {
									class: "line-row",
									children: [/* @__PURE__ */ Z("input", {
										type: "text",
										value: t,
										placeholder: "8.8.8.8",
										onInput: (t) => k(e, n, t.target.value)
									}), /* @__PURE__ */ Z("button", {
										class: "btn-inline secondary",
										title: "移除",
										onClick: () => A(e, n),
										children: "✕"
									})]
								}, n)), /* @__PURE__ */ Z("button", {
									class: "add-line",
									onClick: () => O(e),
									children: "+ serverIP"
								})]
							})]
						})
					]
				}, t)),
				/* @__PURE__ */ Z("button", {
					class: "add-line",
					onClick: te,
					children: "+ 添加 upstream"
				})
			]
		}) : null,
		tr.includes(r) ? /* @__PURE__ */ Z("div", {
			class: "field",
			children: [/* @__PURE__ */ Z("label", { children: ["rule ", /* @__PURE__ */ Z("span", {
				class: "hint",
				children: "一行一条 · 支持 v2fly:cn、include:…、!黑名单、keyword:、regexp:"
			})] }), /* @__PURE__ */ Z("div", {
				class: "row-list",
				children: [
					v.length === 0 ? /* @__PURE__ */ Z("p", {
						class: "muted tiny",
						style: "margin:0",
						children: "没有规则 —— 该 resolver 会接下它作用域内的全部查询。"
					}) : null,
					v.map((e, t) => /* @__PURE__ */ Z("div", {
						class: `line-row${i === t ? " dragging" : ""}${o === t ? " dragover" : ""}`,
						onDragOver: (e) => {
							e.preventDefault(), s(t);
						},
						onDragLeave: () => s((e) => e === t ? -1 : e),
						onDrop: (e) => {
							e.preventDefault(), ee(t);
						},
						children: [
							/* @__PURE__ */ Z("span", {
								class: "lr-handle",
								title: "拖动排序",
								draggable: !0,
								onDragStart: (e) => {
									a(t), e.dataTransfer && (e.dataTransfer.effectAllowed = "move");
								},
								onDragEnd: () => {
									a(-1), s(-1);
								},
								children: "∷"
							}),
							/* @__PURE__ */ Z("input", {
								type: "text",
								value: e,
								spellcheck: !1,
								placeholder: "example.com / v2fly:cn / !blocked.com",
								onInput: (e) => x(t, e.target.value)
							}),
							/* @__PURE__ */ Z("span", {
								class: "arrows",
								children: [/* @__PURE__ */ Z("button", {
									class: "btn-inline secondary",
									title: "上移",
									disabled: t === 0,
									onClick: () => C(t, -1),
									children: "↑"
								}), /* @__PURE__ */ Z("button", {
									class: "btn-inline secondary",
									title: "下移",
									disabled: t === v.length - 1,
									onClick: () => C(t, 1),
									children: "↓"
								})]
							}),
							/* @__PURE__ */ Z("button", {
								class: "btn-inline secondary",
								title: "删除规则",
								onClick: () => S(t),
								children: "✕"
							})
						]
					}, t)),
					/* @__PURE__ */ Z("button", {
						class: "add-line",
						onClick: b,
						children: "+ 添加规则"
					})
				]
			})]
		}) : null,
		r === "filter" || r === "mock" ? /* @__PURE__ */ Z("fieldset", {
			class: "field qtype-field",
			children: [/* @__PURE__ */ Z("legend", { children: ["queryType ", /* @__PURE__ */ Z("span", {
				class: "hint",
				children: "匹配这些记录类型（空 = 全部）"
			})] }), /* @__PURE__ */ Z("div", {
				class: "qtype-grid",
				children: er.map((e) => /* @__PURE__ */ Z("label", {
					class: `qtype-chip${w(e) ? " on" : ""}`,
					children: [/* @__PURE__ */ Z("input", {
						type: "checkbox",
						class: "sr-only",
						checked: w(e),
						onChange: () => T(e)
					}), /* @__PURE__ */ Z("span", { children: e })]
				}, e))
			})]
		}) : null,
		r === "mock" ? /* @__PURE__ */ Z("div", {
			class: "field",
			children: [/* @__PURE__ */ Z("label", { children: ["answer ", /* @__PURE__ */ Z("span", {
				class: "hint",
				children: "命中时返回的固定 IP"
			})] }), /* @__PURE__ */ Z("input", {
				type: "text",
				value: t.answer || "",
				placeholder: "192.168.1.1",
				onInput: (e) => h("answer", e.target.value)
			})]
		}) : null,
		r === "file" ? /* @__PURE__ */ Z(y, { children: [
			/* @__PURE__ */ Z("div", {
				class: "field-row",
				children: [/* @__PURE__ */ Z("div", {
					class: "field",
					children: [/* @__PURE__ */ Z("label", { children: "fileType" }), /* @__PURE__ */ Z("select", {
						value: t.fileType || "host",
						onChange: (e) => h("fileType", e.target.value),
						children: [/* @__PURE__ */ Z("option", {
							value: "host",
							children: "host"
						}), /* @__PURE__ */ Z("option", {
							value: "lease",
							children: "lease"
						})]
					})]
				}), /* @__PURE__ */ Z("div", {
					class: "field",
					children: [/* @__PURE__ */ Z("label", { children: "refreshInterval" }), /* @__PURE__ */ Z("input", {
						type: "text",
						value: t.refreshInterval || "",
						placeholder: "10m",
						onInput: (e) => g("refreshInterval", e.target.value)
					})]
				})]
			}),
			/* @__PURE__ */ Z("div", {
				class: "field",
				children: [
					/* @__PURE__ */ Z("label", { children: ["location ", /* @__PURE__ */ Z("span", {
						class: "hint",
						children: "保存时会校验路径"
					})] }),
					/* @__PURE__ */ Z("input", {
						type: "text",
						value: t.location || "",
						placeholder: "/tmp/dhcp.leases 或 system",
						onInput: (e) => h("location", e.target.value)
					}),
					(t.location || "") === "system" ? /* @__PURE__ */ Z("div", {
						class: "notice notice-warn",
						style: "margin-top:.4rem",
						children: [/* @__PURE__ */ Z("strong", { children: "system" }), " = 读操作系统 hosts 文件。非 system 的路径必须在磁盘上存在， 否则保存会被拒（409）。"]
					}) : null
				]
			}),
			/* @__PURE__ */ Z("details", {
				class: "adv",
				children: [
					/* @__PURE__ */ Z("summary", { children: "Advanced · extraContent / extraConfig" }),
					/* @__PURE__ */ Z("div", {
						class: "field",
						children: [/* @__PURE__ */ Z("label", { children: ["extraContent ", /* @__PURE__ */ Z("span", {
							class: "hint",
							children: "内联的 host/lease 行"
						})] }), /* @__PURE__ */ Z("textarea", {
							rows: 4,
							value: t.extraContent || "",
							placeholder: "1.1.1.1 a.com b.com",
							onInput: (e) => g("extraContent", e.target.value)
						})]
					}),
					/* @__PURE__ */ Z("div", {
						class: "field",
						children: [
							/* @__PURE__ */ Z("label", { children: ["extraConfig ", /* @__PURE__ */ Z("span", {
								class: "hint",
								children: "key → value（如 domain → lan）"
							})] }),
							/* @__PURE__ */ Z("div", {
								class: "row-list",
								children: [c.map((e, t) => /* @__PURE__ */ Z("div", {
									class: "kv-row",
									children: [
										/* @__PURE__ */ Z("input", {
											class: "k",
											type: "text",
											value: e.k,
											spellcheck: !1,
											placeholder: "key",
											onInput: (e) => F(t, e.target.value)
										}),
										/* @__PURE__ */ Z("input", {
											class: "v",
											type: "text",
											value: e.v,
											spellcheck: !1,
											placeholder: "value",
											onInput: (e) => ne(t, e.target.value)
										}),
										/* @__PURE__ */ Z("button", {
											class: "btn-inline secondary",
											title: "移除",
											onClick: () => I(t),
											children: "✕"
										})
									]
								}, e.id)), /* @__PURE__ */ Z("button", {
									class: "add-line",
									onClick: P,
									children: "+ key/value"
								})]
							}),
							c.some((e) => e.k === "") ? /* @__PURE__ */ Z("p", {
								class: "muted tiny",
								style: "margin:.35rem 0 0",
								children: "key 为空的行不会被保存。"
							}) : null,
							L.length ? /* @__PURE__ */ Z("div", {
								class: "notice notice-warn",
								style: "margin-top:.4rem",
								children: [/* @__PURE__ */ Z("strong", { children: ["重复的 key：", L.join("、")] }), /* @__PURE__ */ Z("code", { children: "同名 key 只会保留最后一行的值，请改名或删掉多余的行。" })]
							}) : null
						]
					})
				]
			})
		] }) : null,
		r === "forward" || r === "preloader" ? /* @__PURE__ */ Z("details", {
			class: "adv",
			children: [
				/* @__PURE__ */ Z("summary", { children: "Advanced · timeout / serverIP / nftset" }),
				/* @__PURE__ */ Z("div", {
					class: "field",
					children: [/* @__PURE__ */ Z("label", { children: "config.timeout" }), /* @__PURE__ */ Z("input", {
						type: "text",
						value: t.config && t.config.timeout || "",
						placeholder: "3s",
						onInput: (e) => E(t, e.target.value)
					})]
				}),
				/* @__PURE__ */ Z("div", {
					class: "field",
					children: [/* @__PURE__ */ Z("label", { children: ["config.serverIP ", /* @__PURE__ */ Z("span", {
						class: "hint",
						children: "DoH/DoT 的 bootstrap IP"
					})] }), /* @__PURE__ */ Z("div", {
						class: "row-list",
						children: [D(t).map((e, n) => /* @__PURE__ */ Z("div", {
							class: "line-row",
							children: [/* @__PURE__ */ Z("input", {
								type: "text",
								value: e,
								placeholder: "8.8.8.8",
								onInput: (e) => k(t, n, e.target.value)
							}), /* @__PURE__ */ Z("button", {
								class: "btn-inline secondary",
								title: "移除",
								onClick: () => A(t, n),
								children: "✕"
							})]
						}, n)), /* @__PURE__ */ Z("button", {
							class: "add-line",
							onClick: () => O(t),
							children: "+ serverIP"
						})]
					})]
				}),
				R
			]
		}) : null,
		r === "forward-group" || r === "file" ? /* @__PURE__ */ Z("details", {
			class: "adv",
			children: [/* @__PURE__ */ Z("summary", { children: "Advanced · nftset" }), R]
		}) : null,
		/* @__PURE__ */ Z("div", {
			class: "detail-actions",
			children: /* @__PURE__ */ Z("button", {
				class: "btn-danger",
				onClick: e.onDelete,
				children: "删除该 resolver"
			})
		})
	] });
}
// src/Config.tsx
var cr = 0;
function lr({ api: e, onAuthRequired: t, onDirtyChange: n, retryToken: r, children: i }) {
	let [a, o] = J(!1), [s, c] = J(""), [l, u] = J(!1), [d, f] = J({
		addr: "",
		http: "",
		nftset_table: "",
		ttl: ""
	}), [p, m] = J([]), [h, g] = J(""), [_, v] = J(-1), [b, x] = J(!1), [S, C] = J(!1), [ee, w] = J(!1), [T, E] = J({ kind: "" }), [D, O] = J(!1), [k, A] = J({ kind: "" }), [j, te] = J(() => /* @__PURE__ */ new Map()), [M, N] = J(!1), [P, F] = J("list"), [, ne] = J(0), I = Y(() => ne((e) => e + 1), []), [L, R] = J(-1), [re, B] = J(-1), V = de(null), H = de(null), ie = de(null), U = de(!1), ae = "add-resolver-menu";
	ue(() => {
		n?.(b);
	}, [b, n]);
	let W = Y(() => E({ kind: "" }), []), G = Y(() => {
		x(!0), w(!1), E((e) => e.kind === "ok" ? { kind: "" } : e), I();
	}, [I]), K = Y((e, t) => {
		let n = e?.config || {};
		g(e?.version || ""), f({
			addr: n.addr || "",
			http: n.http || "",
			nftset_table: n.nftset_table || "",
			ttl: n.ttl || ""
		});
		let r = Array.isArray(n.resolvers) ? n.resolvers : [];
		r.forEach((e) => {
			e[$] = ++cr;
		}), te(new Map(r.map((e) => [e[$], {
			type: String(e.type || ""),
			name: String(e.name || "")
		}]))), m(r), v(t != null && t >= 0 && t < r.length ? t : r.length ? 0 : -1), x(!1), w(!1);
	}, []), oe = Y(async (n) => {
		o(!0), c(""), W();
		try {
			let { status: t, data: r } = await e.get("/config");
			if (t !== 200) throw Error(`HTTP ${t}${r?.error ? " — " + r.error : ""}`);
			K(r, n), u(!0);
		} catch (e) {
			if (e instanceof z) {
				t();
				return;
			}
			c(e instanceof Error ? e.message : String(e));
		} finally {
			o(!1);
		}
	}, [
		e,
		K,
		W,
		t
	]);
	ue(() => {
		l || a || s || oe();
	}, [r]), ue(() => {
		if (!M) return;
		let e = () => Array.from(ie.current?.querySelectorAll("[role=\"menuitem\"]") ?? []), t = e(), n = U.current ? t.length - 1 : 0;
		U.current = !1, t[n]?.focus();
		let r = (e) => {
			let t = V.current;
			t && !e.composedPath().includes(t) && N(!1);
		}, i = (t) => {
			let n = e();
			if (n.length === 0) return;
			let r = V.current?.getRootNode(), i = r && "activeElement" in r ? r.activeElement : document.activeElement, a = n.indexOf(i);
			switch (t.key) {
				case "ArrowDown":
					t.preventDefault(), n[a >= 0 ? (a + 1) % n.length : 0]?.focus();
					break;
				case "ArrowUp":
					t.preventDefault(), n[a >= 0 ? (a - 1 + n.length) % n.length : n.length - 1]?.focus();
					break;
				case "Home":
					t.preventDefault(), n[0]?.focus();
					break;
				case "End":
					t.preventDefault(), n[n.length - 1]?.focus();
					break;
				case "Escape":
					t.preventDefault(), t.stopPropagation(), N(!1), H.current?.focus();
					break;
				case "Tab": H.current?.focus(), N(!1);
			}
		};
		return window.addEventListener("click", r), window.addEventListener("keydown", i), () => {
			window.removeEventListener("click", r), window.removeEventListener("keydown", i);
		};
	}, [M]);
	let q = _ >= 0 && _ < p.length ? p[_] : null, se = S || !b || T.kind === "conflict";
	function ce(e, t) {
		if (e < 0) return;
		let n = e + t;
		if (n < 0 || n >= p.length) return;
		let r = p[e];
		p[e] = p[n], p[n] = r, v(n), G();
	}
	function le(e) {
		if (L < 0) B(-1);
		else {
			if (L !== e) {
				let t = p.splice(L, 1)[0];
				p.splice(e, 0, t), v(e), G();
			}
			R(-1), B(-1);
		}
	}
	function et(e) {
		if (!e) return "";
		if (e.error) {
			if (typeof e.error == "string") return e.error;
			try {
				return JSON.stringify(e.error);
			} catch {
				return String(e.error);
			}
		}
		return "";
	}
	async function tt(n) {
		try {
			let { status: t, data: r } = await e.postJSON("/cache/clear", n);
			return t === 200 && r?.ok ? {
				kind: "ok",
				msg: n.target === "global" ? "全局缓存已清空。" : `preloader ${n.name} 的缓存已清空。`
			} : {
				kind: "error",
				msg: "清空缓存失败",
				detail: et(r) || `HTTP ${t}`
			};
		} catch (e) {
			return e instanceof z ? (t(), null) : {
				kind: "error",
				msg: "清空缓存请求失败",
				detail: e instanceof Error ? e.message : String(e)
			};
		}
	}
	async function nt() {
		O(!0), A({ kind: "" });
		let e = await tt({ target: "global" });
		e && A(e), O(!1);
	}
	let rt = q ? j.get(q[$]) : void 0, it = rt && rt.type === "preloader" ? rt.name : "";
	async function at() {
		C(!0), W();
		try {
			let { status: t, data: n } = await e.postJSON("/config/validate", { resolvers: ar(p) });
			t === 200 && n?.valid ? E({
				kind: "ok",
				msg: "校验通过。"
			}) : E({
				kind: "error",
				msg: "校验失败" + (n?.stage ? `（${n.stage}）` : ""),
				detail: et(n)
			});
		} catch (e) {
			if (e instanceof z) {
				t();
				return;
			}
			E({
				kind: "error",
				msg: "校验请求失败",
				detail: e instanceof Error ? e.message : String(e)
			});
		} finally {
			C(!1);
		}
	}
	async function X() {
		C(!0), W();
		try {
			let { status: t, data: n } = await e.postJSON("/config", {
				version: h,
				resolvers: ar(p)
			});
			if (t === 200 && n?.ok) {
				let t = _, n = await e.get("/config");
				n.status === 200 && K(n.data, t), w(!0), E({
					kind: "ok",
					msg: "已保存，配置已重新加载并热更新生效。"
				});
			} else t === 409 && n?.stage === "version" ? E({ kind: "conflict" }) : E({
				kind: "error",
				msg: "保存失败" + (n?.stage ? `（${n.stage}）` : ""),
				detail: et(n)
			});
		} catch (e) {
			if (e instanceof z) {
				t();
				return;
			}
			E({
				kind: "error",
				msg: "保存请求失败",
				detail: e instanceof Error ? e.message : String(e)
			});
		} finally {
			C(!1);
		}
	}
	return /* @__PURE__ */ Z(y, { children: [
		/* @__PURE__ */ Z("section", {
			class: "section",
			children: [
				/* @__PURE__ */ Z("div", {
					class: "section-head",
					children: [/* @__PURE__ */ Z("h2", {
						class: "section-title",
						children: "服务概览"
					}), /* @__PURE__ */ Z("span", {
						class: "section-actions",
						children: [/* @__PURE__ */ Z("span", {
							class: "head-note",
							children: "顶层字段只读，改请直接编辑配置文件"
						}), /* @__PURE__ */ Z("button", {
							class: "secondary",
							disabled: D,
							onClick: () => void nt(),
							children: "清空全局缓存"
						})]
					})]
				}),
				a ? /* @__PURE__ */ Z(an, { label: "加载配置…" }) : null,
				s ? /* @__PURE__ */ Z("div", { children: [/* @__PURE__ */ Z(Q, {
					title: "配置加载失败",
					detail: s
				}), /* @__PURE__ */ Z("button", {
					class: "secondary",
					style: "margin-top:.75rem",
					onClick: () => void oe(),
					children: "重试"
				})] }) : null,
				!a && !s ? /* @__PURE__ */ Z("div", {
					class: "ro-grid",
					children: [
						/* @__PURE__ */ Z("span", { children: [/* @__PURE__ */ Z("span", {
							class: "k",
							children: "addr"
						}), /* @__PURE__ */ Z("span", {
							class: "v",
							children: d.addr || "—"
						})] }),
						/* @__PURE__ */ Z("span", { children: [/* @__PURE__ */ Z("span", {
							class: "k",
							children: "http"
						}), /* @__PURE__ */ Z("span", {
							class: "v",
							children: d.http || "—"
						})] }),
						/* @__PURE__ */ Z("span", { children: [/* @__PURE__ */ Z("span", {
							class: "k",
							children: "nftset_table"
						}), /* @__PURE__ */ Z("span", {
							class: "v",
							children: d.nftset_table || "(default)"
						})] }),
						/* @__PURE__ */ Z("span", { children: [/* @__PURE__ */ Z("span", {
							class: "k",
							children: "ttl"
						}), /* @__PURE__ */ Z("span", {
							class: "v",
							children: d.ttl || "—"
						})] }),
						/* @__PURE__ */ Z("span", { children: [/* @__PURE__ */ Z("span", {
							class: "k",
							children: "version"
						}), /* @__PURE__ */ Z("span", {
							class: "v",
							children: h ? h.slice(0, 8) : "—"
						})] })
					]
				}) : null,
				k.kind ? /* @__PURE__ */ Z("div", {
					style: "margin-top:1rem",
					children: k.kind === "ok" ? /* @__PURE__ */ Z(on, { text: k.msg || "" }) : /* @__PURE__ */ Z(Q, {
						title: k.msg || "出错了",
						detail: k.detail
					})
				}) : null
			]
		}),
		i,
		s ? null : /* @__PURE__ */ Z("section", {
			class: "section section-resolvers",
			children: [
				/* @__PURE__ */ Z("div", {
					class: "section-head",
					children: [/* @__PURE__ */ Z("h2", {
						class: "section-title",
						children: "解析器"
					}), /* @__PURE__ */ Z("span", {
						class: "section-actions",
						children: [
							b && !ee ? /* @__PURE__ */ Z("span", {
								class: "badge badge-warn",
								children: "未保存"
							}) : null,
							ee ? /* @__PURE__ */ Z("span", {
								class: "badge badge-ok",
								children: "已保存"
							}) : null,
							/* @__PURE__ */ Z("button", {
								class: "secondary",
								disabled: S || !l,
								onClick: () => void at(),
								children: "校验"
							}),
							/* @__PURE__ */ Z("button", {
								disabled: se,
								"aria-busy": S,
								onClick: () => void X(),
								children: S ? "保存中…" : "保存"
							})
						]
					})]
				}),
				a ? /* @__PURE__ */ Z(an, { label: "加载配置…" }) : null,
				!a && !l ? /* @__PURE__ */ Z(sn, {
					title: "配置还没加载",
					hint: "填入上方的 API key 后会自动加载"
				}) : null,
				!a && l ? /* @__PURE__ */ Z("div", {
					class: "master-detail",
					"data-view": P,
					children: [/* @__PURE__ */ Z("div", {
						class: "master",
						children: [
							/* @__PURE__ */ Z("div", {
								class: "master-head",
								children: "顺序即优先级，第一条命中的生效"
							}),
							p.length === 0 ? /* @__PURE__ */ Z("div", {
								class: "r-list",
								children: /* @__PURE__ */ Z(sn, {
									title: "还没有 resolver",
									hint: "用下方「+ 添加」新建一个"
								})
							}) : /* @__PURE__ */ Z("ul", {
								class: "r-list",
								children: p.map((e, t) => /* @__PURE__ */ Z("li", {
									class: `r-row${L === t ? " dragging" : ""}${re === t ? " dragover" : ""}`,
									draggable: !0,
									onDragStart: (e) => {
										R(t), e.dataTransfer && (e.dataTransfer.effectAllowed = "move");
									},
									onDragOver: (e) => {
										e.preventDefault(), B(t);
									},
									onDragLeave: () => B((e) => e === t ? -1 : e),
									onDrop: (e) => {
										e.preventDefault(), le(t);
									},
									onDragEnd: () => {
										R(-1), B(-1);
									},
									children: /* @__PURE__ */ Z("button", {
										type: "button",
										class: "r-item",
										"aria-current": t === _ ? "true" : void 0,
										onClick: () => function(e) {
											v(e), F("detail");
										}(t),
										children: [
											/* @__PURE__ */ Z("span", {
												class: "r-handle",
												"aria-hidden": "true",
												title: "拖动排序",
												children: "∷"
											}),
											/* @__PURE__ */ Z("span", {
												class: "r-idx",
												children: t + 1
											}),
											/* @__PURE__ */ Z("span", {
												class: `r-label${e.name ? "" : " unnamed"}`,
												children: e.name || `(${e.type || "?"})`
											}),
											/* @__PURE__ */ Z("span", {
												class: "badge",
												children: e.type || "?"
											})
										]
									})
								}, e[$]))
							}),
							/* @__PURE__ */ Z("div", {
								class: "master-foot",
								children: [
									/* @__PURE__ */ Z("div", {
										class: "add-wrap",
										ref: V,
										children: [/* @__PURE__ */ Z("button", {
											ref: H,
											type: "button",
											class: "secondary",
											"aria-haspopup": "menu",
											"aria-expanded": M,
											"aria-controls": ae,
											onClick: () => N((e) => !e),
											onKeyDown: (e) => {
												M || e.key !== "ArrowDown" && e.key !== "ArrowUp" || (e.preventDefault(), U.current = e.key === "ArrowUp", N(!0));
											},
											children: "+ 添加 ▾"
										}), M ? /* @__PURE__ */ Z("div", {
											id: ae,
											ref: ie,
											class: "add-menu",
											role: "menu",
											"aria-label": "添加解析器类型",
											children: dn.map((e) => /* @__PURE__ */ Z("button", {
												type: "button",
												role: "menuitem",
												tabIndex: -1,
												onClick: () => function(e) {
													N(!1);
													let t = rr(e);
													t[$] = ++cr, p.push(t), v(p.length - 1), F("detail"), G();
												}(e),
												children: e
											}, e))
										}) : null]
									}),
									/* @__PURE__ */ Z("span", { class: "spacer" }),
									/* @__PURE__ */ Z("button", {
										class: "secondary",
										title: "上移",
										"aria-label": "上移",
										disabled: _ <= 0,
										onClick: () => ce(_, -1),
										children: "↑"
									}),
									/* @__PURE__ */ Z("button", {
										class: "secondary",
										title: "下移",
										"aria-label": "下移",
										disabled: _ < 0 || _ === p.length - 1,
										onClick: () => ce(_, 1),
										children: "↓"
									})
								]
							})
						]
					}), /* @__PURE__ */ Z("div", {
						class: "detail",
						children: q ? /* @__PURE__ */ Z(sr, {
							resolver: q,
							onChange: G,
							onBack: () => F("list"),
							onDelete: function() {
								_ < 0 || (p.splice(_, 1), p.length === 0 ? v(-1) : _ >= p.length && v(p.length - 1), F(p.length ? "detail" : "list"), G());
							},
							runningPreloader: it,
							onClearCache: () => tt({
								target: "preloader",
								name: it
							})
						}, q[$]) : /* @__PURE__ */ Z(sn, {
							title: p.length ? "还没有选中 resolver" : "还没有 resolver",
							hint: p.length ? "在左侧列表里点一个来编辑" : "用左侧「+ 添加」新建一个"
						})
					})]
				}) : null,
				/* @__PURE__ */ Z("div", {
					style: "margin-top:1rem",
					children: [
						T.kind === "ok" ? /* @__PURE__ */ Z(on, { text: T.msg || "" }) : null,
						T.kind === "error" ? /* @__PURE__ */ Z(Q, {
							title: T.msg || "出错了",
							detail: T.detail
						}) : null,
						T.kind === "conflict" ? /* @__PURE__ */ Z("div", {
							class: "notice notice-err",
							children: [
								/* @__PURE__ */ Z("strong", { children: "配置已在别处变更" }),
								/* @__PURE__ */ Z("code", { children: "加载之后配置被别处改过了。重新加载会丢弃你本地未保存的改动。" }),
								/* @__PURE__ */ Z("div", {
									style: "margin-top:.6rem",
									children: /* @__PURE__ */ Z("button", {
										onClick: () => {
											W(), oe();
										},
										children: "重新加载（丢弃本地改动）"
									})
								})
							]
						}) : null
					]
				})
			]
		})
	] });
}
// src/main.tsx
function ur(e, t) {
	if (customElements.get(e)) return;
	class n extends HTMLElement {
		constructor(...e) {
			super(...e), this.mount = null;
		}
		connectedCallback() {
			this.hasAttribute("data-theme") || this.setAttribute("data-theme", "light");
			let e = this.shadowRoot ?? this.attachShadow({ mode: "open" });
			if (!this.mount) {
				let t = document.createElement("style");
				t.textContent = L, e.appendChild(t), this.mount = document.createElement("div"), this.mount.className = "pico", e.appendChild(this.mount);
			}
			I(/* @__PURE__ */ Z(t, { api: re(this.getAttribute("api-base") || "/api") }), this.mount);
		}
		disconnectedCallback() {
			this.mount && I(null, this.mount);
		}
	}
	customElements.define(e, n);
}
ur(
	"dns-card",
	// src/Card.tsx
	function({ api: e }) {
		let [t, n] = J(null), [r, i] = J(""), [a, o] = J(!0), [s, c] = J(!1), [l, u] = J(0), d = Y(() => c(!0), []);
		return ue(() => {
			let t = !1;
			return o(!0), i(""), e.get("/config").then(({ status: e, data: r }) => {
				if (t) return;
				if (e !== 200) {
					i(`HTTP ${e}`);
					return;
				}
				let a = r?.config || {};
				n({
					addr: a.addr || "",
					http: a.http || "",
					ttl: a.ttl || "",
					resolverCount: Array.isArray(a.resolvers) ? a.resolvers.length : 0
				});
			}).catch((e) => {
				t || (e instanceof z ? c(!0) : i(e instanceof Error ? e.message : String(e)));
			}).finally(() => {
				t || o(!1);
			}), () => {
				t = !0;
			};
		}, [e, l]), s ? /* @__PURE__ */ Z(cn, {
			api: e,
			onSubmit: () => {
				c(!1), u((e) => e + 1);
			}
		}) : /* @__PURE__ */ Z("div", { children: [
			a ? /* @__PURE__ */ Z(an, { label: "加载中…" }) : null,
			r ? /* @__PURE__ */ Z(Q, {
				title: "状态不可用",
				detail: r
			}) : null,
			t ? /* @__PURE__ */ Z("div", {
				class: "card-stats",
				children: [
					/* @__PURE__ */ Z("span", { children: [/* @__PURE__ */ Z("span", {
						class: "k",
						children: "resolvers"
					}), /* @__PURE__ */ Z("span", {
						class: "v",
						children: t.resolverCount
					})] }),
					/* @__PURE__ */ Z("span", { children: [/* @__PURE__ */ Z("span", {
						class: "k",
						children: "dns"
					}), /* @__PURE__ */ Z("span", {
						class: "v",
						children: t.addr || "—"
					})] }),
					/* @__PURE__ */ Z("span", { children: [/* @__PURE__ */ Z("span", {
						class: "k",
						children: "http"
					}), /* @__PURE__ */ Z("span", {
						class: "v",
						children: t.http || "—"
					})] }),
					/* @__PURE__ */ Z("span", { children: [/* @__PURE__ */ Z("span", {
						class: "k",
						children: "ttl"
					}), /* @__PURE__ */ Z("span", {
						class: "v",
						children: t.ttl || "—"
					})] })
				]
			}) : null,
			/* @__PURE__ */ Z(ln, {
				api: e,
				onAuthRequired: d,
				compact: !0
			}, `card-lookup-${l}`)
		] });
	}
), ur(
	"dns-panel",
	// src/Panel.tsx
	function({ api: e }) {
		let [t, n] = J(!1), [r, i] = J(0), a = de(!1), o = Y(() => n(!0), []), s = Y((e) => {
			a.current = e;
		}, []);
		return ue(() => {
			let e = (e) => {
				a.current && (e.preventDefault(), e.returnValue = "");
			};
			return window.addEventListener("beforeunload", e), () => window.removeEventListener("beforeunload", e);
		}, []), /* @__PURE__ */ Z("div", {
			class: "panel",
			children: [t ? /* @__PURE__ */ Z("div", {
				style: "margin-bottom:1rem",
				children: /* @__PURE__ */ Z(cn, {
					api: e,
					onSubmit: () => {
						n(!1), i((e) => e + 1);
					}
				})
			}) : null, /* @__PURE__ */ Z(lr, {
				api: e,
				onAuthRequired: o,
				onDirtyChange: s,
				retryToken: r,
				children: /* @__PURE__ */ Z(ln, {
					api: e,
					onAuthRequired: o
				}, `lookup-${r}`)
			})]
		});
	}
);
