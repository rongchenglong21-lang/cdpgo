package ax

// snapshotJS is the JavaScript code injected into the page to build an
// accessibility tree by traversing the DOM. It returns a JSON object with:
//   - tree: the accessibility tree structure
//   - interactables: flat array of interactable DOM elements (accessible via
//     Runtime.getProperties on the returned array objectId)
//
// The tree nodes that correspond to interactable elements carry an "iIdx" field
// (index into the interactables array) so the Go side can map ref IDs to objectIDs.
const snapshotJS = `(function() {
  var interactables = [];
  var interactableRoles = {
    'button':true, 'link':true, 'textbox':true, 'combobox':true,
    'searchbox':true, 'spinbutton':true, 'slider':true,
    'checkbox':true, 'radio':true, 'switch':true,
    'menuitem':true, 'menuitemcheckbox':true, 'menuitemradio':true,
    'option':true, 'tab':true, 'treeitem':true
  };

  function getRole(el) {
    // Explicit ARIA role takes priority.
    var explicit = el.getAttribute('role');
    if (explicit) return explicit;
    // Use computedRole if available (Chromium).
    if (typeof el.computedRole === 'string' && el.computedRole) return el.computedRole;
    // Fallback based on tag name.
    var tag = el.tagName;
    switch(tag) {
      case 'A': return el.hasAttribute('href') ? 'link' : 'generic';
      case 'BUTTON': return 'button';
      case 'INPUT':
        var t = (el.type||'text').toLowerCase();
        if (t==='checkbox') return 'checkbox';
        if (t==='radio') return 'radio';
        if (t==='range') return 'slider';
        if (t==='number') return 'spinbutton';
        if (t==='search') return 'searchbox';
        if (t==='submit'||t==='reset'||t==='button'||t==='image') return 'button';
        return 'textbox';
      case 'TEXTAREA': return 'textbox';
      case 'SELECT': return 'combobox';
      case 'IMG': return 'img';
      case 'H1': case 'H2': case 'H3': case 'H4': case 'H5': case 'H6': return 'heading';
      case 'NAV': return 'navigation';
      case 'MAIN': return 'main';
      case 'HEADER': return 'banner';
      case 'FOOTER': return 'contentinfo';
      case 'ASIDE': return 'complementary';
      case 'FORM': return 'form';
      case 'TABLE': return 'table';
      case 'THEAD': case 'TBODY': case 'TFOOT': return 'rowgroup';
      case 'TR': return 'row';
      case 'TH': return 'columnheader';
      case 'TD': return 'cell';
      case 'UL': case 'OL': return 'list';
      case 'LI': return 'listitem';
      case 'OPTION': return 'option';
      case 'DIALOG': return 'dialog';
      case 'DETAILS': return 'group';
      case 'SUMMARY': return 'button';
      case 'PROGRESS': return 'progressbar';
      case 'SECTION':
        return (el.hasAttribute('aria-label')||el.hasAttribute('aria-labelledby')) ? 'region' : 'generic';
      default: return 'generic';
    }
  }

  function getName(el, role) {
    // aria-labelledby
    var labelledby = el.getAttribute('aria-labelledby');
    if (labelledby) {
      var parts = [];
      labelledby.split(/\s+/).forEach(function(id) {
        var ref = document.getElementById(id);
        if (ref) parts.push((ref.innerText||'').trim());
      });
      if (parts.length) return parts.join(' ');
    }
    // aria-label
    var label = el.getAttribute('aria-label');
    if (label) return label;
    // <label for="...">
    if (el.id) {
      var lbl = document.querySelector('label[for="'+CSS.escape(el.id)+'"]');
      if (lbl) return (lbl.innerText||'').trim();
    }
    // Enclosing <label>
    var parent = el.closest('label');
    if (parent && parent !== el) {
      var t = (parent.innerText||'').trim();
      if (t) return t;
    }
    // title, alt, placeholder
    if (el.title) return el.title;
    if (el.alt) return el.alt;
    if (el.placeholder) return el.placeholder;
    // img alt
    if (role === 'img') return el.getAttribute('alt')||'';
    // heading/link/button: inner text
    if (role==='heading'||role==='link'||role==='button'||role==='tab'||role==='menuitem'||
        role==='menuitemcheckbox'||role==='menuitemradio'||role==='treeitem'||role==='option') {
      return (el.innerText||'').trim().substring(0, 200);
    }
    return '';
  }

  function isVisible(el) {
    if (el.hasAttribute('aria-hidden') && el.getAttribute('aria-hidden')==='true') return false;
    if (el.hidden) return false;
    var style = window.getComputedStyle(el);
    if (style.display==='none' || style.visibility==='hidden') return false;
    return true;
  }

  function getLevel(el, role) {
    var ariaLevel = el.getAttribute('aria-level');
    if (ariaLevel) return parseInt(ariaLevel, 10)||0;
    if (role==='heading') {
      var m = el.tagName.match(/^H(\d)$/);
      if (m) return parseInt(m[1],10);
    }
    return 0;
  }

  function getValue(el, role) {
    if (role==='textbox'||role==='searchbox'||role==='spinbutton'||role==='combobox') {
      if (el.tagName==='INPUT'||el.tagName==='TEXTAREA') return el.value||'';
      if (el.tagName==='SELECT') return el.value||'';
      if (el.isContentEditable) return (el.innerText||'').trim();
    }
    if (role==='slider'||role==='progressbar') return el.value!==undefined?String(el.value):'';
    return '';
  }

  function visit(el) {
    if (!el || el.nodeType !== 1) return null;
    if (!isVisible(el)) return null;

    var role = getRole(el);
    var name = getName(el, role);
    var children = [];

    // Recurse children.
    for (var i = 0; i < el.children.length; i++) {
      var child = visit(el.children[i]);
      if (child) children.push(child);
    }

    // Collect text content for leaf nodes.
    var textContent = '';
    if (children.length === 0 && role !== 'textbox' && role !== 'searchbox') {
      textContent = (el.innerText||'').trim();
      // If text equals name, don't duplicate.
      if (textContent === name) textContent = '';
    }

    // Skip generic wrappers with no name and single/no children.
    if (role==='generic' && !name) {
      if (children.length === 0 && !textContent) return null;
      if (children.length === 1) return children[0];
    }

    var node = {role: role};
    if (name) node.name = name;

    var value = getValue(el, role);
    if (value) node.value = value;

    var level = getLevel(el, role);
    if (level) node.level = level;

    // States.
    if (el.disabled || el.getAttribute('aria-disabled')==='true') node.disabled = true;
    if (el.required || el.getAttribute('aria-required')==='true') node.required = true;
    if (el.readOnly || el.getAttribute('aria-readonly')==='true') node.readonly = true;

    var checked = el.getAttribute('aria-checked');
    if (checked !== null) {
      node.checked = checked;
    } else if ((el.type==='checkbox'||el.type==='radio') && el.checked !== undefined) {
      node.checked = el.checked ? 'true' : 'false';
    }

    var expanded = el.getAttribute('aria-expanded');
    if (expanded !== null) node.expanded = expanded;

    if (el.getAttribute('aria-selected')==='true') node.selected = true;
    if (document.activeElement === el) node.focused = true;
    if (el.getAttribute('aria-invalid')==='true') node.invalid = true;
    if (el.getAttribute('aria-modal')==='true') node.modal = true;

    // URL for links.
    if (role==='link' && el.href) node.url = el.href;

    // Track interactable elements.
    if (interactableRoles[role] && !node.disabled) {
      node.iIdx = interactables.length;
      interactables.push(el);
    }

    if (textContent) node.text = textContent;
    if (children.length) node.children = children;

    return node;
  }

  var tree = visit(document.body);
  if (!tree) tree = {role:'document', name: document.title};
  // Wrap with document role.
  var root = {role:'document', name: document.title};
  if (tree.role !== 'document') {
    root.children = [tree];
  } else {
    root = tree;
    root.name = root.name || document.title;
  }

  return {tree: root, interactables: interactables};
})()`
