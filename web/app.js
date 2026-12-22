'use strict';

(() => {
  const $ = (id) => document.getElementById(id);
  const asArray = (value) => Array.isArray(value) ? value : value == null ? [] : [value];
  const stringValue = (value) => value == null ? '' : typeof value === 'string' ? value : typeof value === 'object' ? JSON.stringify(value) : String(value);
  const escapeHTML = (value) => stringValue(value).replace(/[&<>"']/g, (char) => ({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[char]));
  const escapeXML = (value) => stringValue(value).replace(/[^\u0009\u000a\u000d\u0020-\ud7ff\ue000-\ufffd\u{10000}-\u{10ffff}]/gu, '').replace(/[&<>"']/g, (char) => ({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&apos;'}[char]));
  const formatNumber = (value) => Number.isFinite(Number(value)) && value !== null && value !== '' ? Number(value).toLocaleString('en-US') : '—';
  const textOf = (value) => typeof value === 'string' ? value : value && (value.message || value.detail || value.note || value.title) || stringValue(value);
  const state = {meta:null, signs:[], result:null, request:null, activeTab:'analyzer', busy:false, searching:false, toastTimer:null, entryRequest:0, closed:false, ready:false, loading:true, startupError:false, bootTimer:null, diagramExports:new Map(), phoneticViews:new Map(), lemmaViews:new Map(), recoveryViews:new Map(), matchDetails:new Map(), detailControllers:new Set(), detailGeneration:0, revealing:null, exporting:false, analysisController:null, pendingRequest:null, cancelRequested:false};
  const partOfSpeechLabels = {nominal:'Nouns and adjectives',verb:'Verbs',both:'Nouns, adjectives and verbs',adverb:'Adverbs',conjunction:'Conjunctions',preposition:'Prepositions',all_supported:'All of the above (nouns, adjectives, verbs, adverbs, conjunctions and prepositions)',all:'No filter — all records'};
  const isAnalysisBusy = () => state.busy || state.exporting || Boolean(state.revealing);

  function analysisScope() {
    const selected = state.request && state.request.options && state.request.options.partOfSpeech;
    const partOfSpeech = Object.prototype.hasOwnProperty.call(partOfSpeechLabels,selected) ? selected : 'all';
    return {partOfSpeech,label:partOfSpeechLabels[partOfSpeech],missingSignMode:state.request?.options?.missingSignMode || 'none'};
  }

  function hasIsolatedMissingSign(input) {
    return /(?:^|[\s,;·.\-‐‑‒–—−])\?(?=$|[\s,;·.\-‐‑‒–—−])/u.test(input);
  }

  function effectiveMissingSignMode(request) {
    const mode = request?.options?.missingSignMode || 'none';
    return mode === 'none' && hasIsolatedMissingSign(request?.input || '') ? 'known' : mode;
  }

  function updateMissingSignHelp() {
    const mode = $('missing-sign-input').value;
    showMessage('missing-sign-detected',mode === 'none' && hasIsolatedMissingSign($('text-input').value) ? 'An isolated ? was detected; one missing written sign will be tested at the specified position.' : '');
  }

  const rules = [
  {
    "id": "1",
    "title": "V and CV signs and auxiliary vowels",
    "text": "Hyphens separate written syllabograms, not necessarily spoken syllables. A written vowel may be auxiliary only when the rules for the cluster permit it.",
    "example": "ko-no-so → /knōsos/ · ti-ri-po → /tripos/.",
    "reference": "LexiB_Complete 1.6.6(2).docx, §2 and §3, rules 1–2."
  },
  {
    "id": "2",
    "title": "Vowel quantity, accent and successive identical vowels",
    "text": "Quantity and accent are not systematically marked. Two successive identical vowels may be written once, but are not equated with a long vowel. The revised table permits α or η as the Greek equivalent of long ā.",
    "example": "ko-to-no-ko / ko-to-no-o-ko · ā → α or η.",
    "reference": "LexiB_Complete 1.6.6(2).docx, §2 phonetic table and §4 supplementary conventions."
  },
  {
    "id": "3",
    "title": "Consonant values and Greek equivalents",
    "text": "The k/g/kh, p/b/ph and t/th series and the separate d series are retained. The r series represents r or l. The q series is treated as a single labiovelar: velar reflexes next to u or before j, dental reflexes before e/i and labial reflexes elsewhere, with the Aeolic option before e. Stem boundaries are not inferred automatically. The z series includes z, kj, gj, dj, kʷj, gʷj and the Greek equivalents κι, γι, χι, δι, πι, βι, φι in the table; these are interpretative alternatives, not an established set of historical equivalences. The revised table explicitly lists κκ, ττ, μμ, νν, ππ, λλ, ρρ and σσ among the Greek spellings. The n series includes /n, ŋ/; nasal γ is recognized before γ, κ, χ or ξ. This does not equate every γ with ν. The m series represents /m/, with Greek μ or μμ.",
    "example": "q → κ/γ/χ, τ/δ/θ or π/β/φ, depending on context. Geminate consonants are written like single consonants.",
    "reference": "LexiB_Complete 1.6.6(2).docx, §2 phonetic table and the q/z notes."
  },
  {
    "id": "4",
    "title": "Diphthongs with second element i or u",
    "text": "Ordinary a-quality signs permit a, ā or ai; ordinary e-quality signs permit e, ē or ei. They do not generate au or eu from a single ordinary sign. The dedicated a₄ (au) sign retains au, explicitly written vowel sequences remain available, and o-quality signs retain o, ō, oi or ou. Diphthongs are distinguished from explicit hiatus marked by diaeresis. Greek ωι (also written ῳ) is permitted from one o-quality sign only at the end of the complete word, with no following unwritten final consonant. Within a word, the i of ωι must be represented explicitly, including the existing contextual j → ι rule where applicable; diaeresis still marks hiatus.",
    "example": "ko-to-na / ko-to-i-na → /ktoinā/ · a₃ = ai, a₄ = au. Final o → ωι / ῳ.",
    "reference": "LexiB_Complete 1.6.6(2).docx, §2 phonetic table, a/e/o/a₃/a₄, and the diphthong note."
  },
  {
    "id": "5",
    "title": "Glides w and j",
    "text": "Greek comparison uses w → ϝ or ∅, and the revised rule j → ∅ after i, j → ι after any other vowel. Graphic transitions, consonantal w and the single labiovelar q remain distinct. The i in z sequences is not deleted as j.",
    "example": "w → ϝ / ∅ · j → ∅ after i / ι after another vowel · CwV → CV-wV or Cu-wV.",
    "reference": "LexiB_Complete 1.6.6(2).docx, §2 w/j/z, §3 rule 4 and §4 supplementary conventions."
  },
  {
    "id": "6",
    "title": "Final consonants and final stop plus s",
    "text": "The wholly unwritten final position Y permits ∅, r, n, s, ns, ks, ps or kʷs. Each listed cluster is one terminal alternative; kʷ is a labiovelar, not k plus a w glide. A separate spelling retains a final stop k, p or kʷ and omits s, with an auxiliary written vowel matching the preceding actual vowel in quality. This vowel condition belongs to the written-stop spelling, not to the wholly unwritten Y alternatives.",
    "example": "wa-na-ka → /wanaks/ · to-ra-ka or to-ra → /thōraks/.",
    "reference": "LexiB_Complete 1.6.6(2).docx, §3 rule 5 and §5 formal model."
  },
  {
    "id": "7",
    "title": "Clusters and choice of auxiliary vowel",
    "text": "Orthographic strength follows the hierarchy stop > fricative > nasal > glide > liquid. Full spelling applies when the first consonant has equal or greater strength than the second; otherwise partial spelling applies, subject to the special cases. Full spelling of mn, wr, sm, nw, sw is retained. The auxiliary vowel usually copies the next real vowel; u is also permitted before w. Optional initial S = ∅/s applies only before p, b, pʰ, t, d, tʰ, k, g, kʰ, kʷ, gʷ, kʷʰ. It does not establish a certain reading. Auxiliary i before j is not an independent exception.",
    "example": "a-mi-ni-so → /amnīsos/ · wi-ri-no → /wrīnos/ · ko-wo → /korwos/ · do-wo / du-wo / dwo.",
    "reference": "LexiB_Complete 1.6.6(2).docx, §3 consonant clusters and §5 formal model. The source bibliography also includes Thompson (2024), pp. 232–254."
  },
  {
    "id": "8",
    "title": "Special and additional signs",
    "text": "Special signs retain indivisible values: a₂ → ha with Greek ἁ or α, a₃ → ai, a₄ → au, ra₂ → rra/lla, ro₂ → rro/llo, ra₃ → rai/lai and pu₂ → phu. The revised values override older alternatives for those signs.",
    "example": "ra₂ → /rra, lla/ · ro₂ → /rro, llo/ · pu₂ → /phu/.",
    "reference": "LexiB_Complete 1.6.6(2).docx, §2 special signs and §3 rule 4."
  },
  {
    "id": "9",
    "title": "Clitics and written word boundaries",
    "text": "Enclitics may be written together with the preceding word and proclitics with the following word. The clitic segmentation option is retained. Each proposed segmentation remains a hypothesis to be tested.",
    "example": "Attachment of -qe to a preceding word; the complete written word is retained.",
    "reference": "LexiB_Complete 1.6.6(2).docx, §4 supplementary conventions."
  }
];

  async function api(path, options = {}) {
    const response = await fetch(path, {credentials:'same-origin', cache:'no-store', ...options, headers:{'Accept':'application/json', ...(options.body ? {'Content-Type':'application/json'} : {}), ...options.headers}});
    const type = response.headers.get('content-type') || '';
    let data;
    if (type.includes('application/json')) data = await response.json();
    else {
      const body = await response.text();
      try { data = JSON.parse(body); } catch { data = {error:!response.ok && !/<(?:!doctype|html)/i.test(body) ? body.trim() : 'The application did not return readable data.'}; }
    }
    if (!response.ok) throw new Error(textOf(data.error || data.message || 'The action failed.'));
    return data;
  }

  function showMessage(id, message) {
    const element = $(id);
    element.textContent = message || '';
    element.hidden = !message;
  }

  function toast(message) {
    clearTimeout(state.toastTimer);
    $('toast').textContent = message;
    $('toast').hidden = false;
    state.toastTimer = setTimeout(() => {$('toast').hidden = true;}, 3200);
  }

  function activateTab(name, focus = false) {
    if (!['analyzer','syllabary','lexicons','rules'].includes(name)) name = 'analyzer';
    state.activeTab = name;
    document.querySelectorAll('[data-tab]').forEach((tab) => {
      const active = tab.dataset.tab === name;
      tab.classList.toggle('active', active);
      tab.setAttribute('aria-selected', String(active));
      tab.tabIndex = active ? 0 : -1;
      $(tab.getAttribute('aria-controls')).hidden = !active;
      if (active && focus) tab.focus();
    });
    if (name === 'syllabary') updateSelection();
    history.replaceState(null, '', '#' + name);
  }

  function setBusy(busy) {
    state.busy = busy;
    updateActionState();
    $('results').setAttribute('aria-busy', String(isAnalysisBusy()));
  }

  function updateActionState() {
    $('analyze-button').disabled = isAnalysisBusy() || !state.ready;
    $('analyze-label').textContent = state.loading ? 'Preparing…' : state.busy ? effectiveMissingSignMode(state.pendingRequest) !== 'none' ? 'Testing restorations…' : 'Checking rules…' : 'Analyze text';
    $('analyze-arrow').textContent = state.loading || state.busy ? '⋯' : '→';
    $('cancel-analysis').hidden = !state.busy && !state.exporting;
    $('cancel-analysis').disabled = state.cancelRequested;
    $('dictionary-button').disabled = state.searching || !state.ready;
    const exportAvailable = state.ready && !isAnalysisBusy() && state.result && asArray(state.result.words).length > 0;
    $('export-csv').disabled = !exportAvailable;
    $('export-json').disabled = !exportAvailable;
    document.querySelectorAll('[data-export-diagram], [data-reveal-match], [data-lemma-details-retry], [data-export-lemmas]').forEach((button) => { button.disabled = isAnalysisBusy() || !state.ready; });
  }

  async function pollMetadata() {
    if (state.closed || state.ready || state.startupError) return;
    try {
      const meta = await api('/api/meta');
      if (state.closed) return;
      if (meta.error) {
        state.loading = false; state.startupError = true;
        $('startup-message').classList.add('error');
        $('startup-spinner').hidden = true;
        $('startup-text').textContent = 'Dictionary preparation failed. ' + textOf(meta.error) + ' Close and reopen the application.';
        updateActionState();
        return;
      }
      if (meta.loading) {
        $('startup-text').textContent = (meta.message || 'Preparing embedded dictionaries…') + ' You can enter text or explore the syllabary.';
      } else {
        state.loading = false; state.ready = true;
        renderMeta(meta);
        $('startup-message').hidden = true;
        updateActionState();
        return;
      }
    } catch (error) {
      if (state.closed) return;
      $('startup-text').textContent = 'Waiting for dictionary preparation… If this persists, check that the executable is running.';
    }
    state.bootTimer = setTimeout(pollMetadata, 1000);
  }

  function warningHTML(warnings) {
    const values = asArray(warnings).map(textOf).filter(Boolean);
    return values.length ? '<div class="notice"><ul>' + values.map((value) => '<li>' + escapeHTML(value) + '</li>').join('') + '</ul></div>' : '';
  }

  function ruleNumber(rule) {
    const value = typeof rule === 'object' && rule ? rule.id || rule.rule || rule.title : rule;
    const match = stringValue(value).match(/[1-9](?:\.[1-3])?/);
    return match ? match[0] : stringValue(value);
  }

  function ruleTag(rule) {
    const number = ruleNumber(rule);
    const title = typeof rule === 'object' && rule ? rule.title || rule.detail || '' : '';
    return '<button type="button" class="rule-chip" data-rule="' + escapeHTML(number) + '" title="' + escapeHTML(title) + '">Rule ' + escapeHTML(number) + '</button>';
  }

  function sourcesOf(match) {
    return [...new Set(asArray(match.sources && match.sources.length ? match.sources : match.source).map(stringValue).filter(Boolean))];
  }

  function sourceLabel(source) {
    return /^hesychius$/i.test(stringValue(source)) ? 'Hesychius' : stringValue(source);
  }

  function sourceURL(value) {
    try { const url = new URL(stringValue(value)); return ['https:','http:'].includes(url.protocol) ? url.href : ''; }
    catch { return ''; }
  }

  function sourcesHTML(match) {
    return sourcesOf(match).map((source) => '<span class="badge' + (/^morpheus$/i.test(source) ? ' morpheus' : /^hesychius$/i.test(source) ? ' hesychius' : '') + '" data-source="' + escapeHTML(source) + '">' + escapeHTML(sourceLabel(source)) + '</span>').join('') + (match.experimental ? '<span class="badge experimental">Hypothesis</span>' : '');
  }

  function partsOfSpeechHTML(match) {
    const labels = {nominal:'Noun / adjective',verb:'Verbal form',adverb:'Adverb',conjunction:'Conjunction',preposition:'Preposition',other:'Other part of speech',unknown:'Unclassified'};
    const parts = [...new Set(asArray(match.partsOfSpeech).map((part) => Object.prototype.hasOwnProperty.call(labels,part) ? part : 'unknown'))];
    if (!parts.length) parts.push('unknown');
    return '<div class="match-pos" aria-label="Part of speech">' + parts.map((part) => '<span class="pos-badge" data-part-of-speech="' + part + '">' + labels[part] + '</span>').join('') + '</div>';
  }

  function phoneticText(value) {
    const text = stringValue(value).trim();
    return text ? '/' + text.replace(/^\/+|\/+$/g, '') + '/' : '';
  }

  function entryButtons(match, options = {}) {
    const ids = asArray(match.entryIds || match.entries).map((value) => typeof value === 'object' ? value.id : value).filter((value) => value !== '' && value != null);
    const references = asArray(match.entryReferences).filter((entry) => entry && typeof entry === 'object');
    const seen = new Set();
    const entries = ids.map((id) => {
      const entry = references.find((value) => stringValue(value.id) === stringValue(id)) || {};
      const source = entry.source || (/^hesychius$/i.test(match.source || '') ? 'Hesychius' : 'LSJ');
      return {id,entry,source};
    }).filter(({id,source}) => {
      if (options.onlySource && source.toLowerCase() !== options.onlySource.toLowerCase()) return false;
      if (options.excludeSource && source.toLowerCase() === options.excludeSource.toLowerCase()) return false;
      const identity = source.toLowerCase() + ':' + stringValue(id);
      if (seen.has(identity)) return false;
      seen.add(identity); return true;
    });
    const tag = options.inline ? 'span' : 'div';
    return entries.length ? '<' + tag + ' class="entry-buttons' + (options.inline ? ' lemma-header-entries' : '') + '">' + entries.map(({id,entry,source}, index) => {
      const label = sourceLabel(source);
      const title = [label,entry.headword || match.lemma,entry.reference].filter(Boolean).join(' · ');
      return '<button type="button" class="entry-link" data-entry="' + escapeHTML(id) + '" data-entry-source="' + escapeHTML(source) + '" title="' + escapeHTML(title) + '">Open entry · ' + escapeHTML(label) + (entries.length > 1 ? ' ' + (index + 1) : '') + '</button>';
    }).join('') + '</' + tag + '>' : '';
  }

  function analysisText(match) {
    return asArray(match.analysis || match.analyses).map((item) => typeof item === 'object' ? [item.lemma, item.analysis || item.description || item.morphology || stringValue(item)].filter(Boolean).join(' — ') : stringValue(item)).join('\n');
  }

  function renderMatch(match, index = 0, expandDetails = false, entryOptions = {}) {
    const hasRecoveryPaths = asArray(match.recoveryPaths).length > 0;
    const matchRules = hasRecoveryPaths ? [] : asArray(match.rules);
    const details = matchRules.filter((rule) => typeof rule === 'object' && rule && (rule.detail || rule.title));
    const analysis = analysisText(match);
    const note = [match.note,match.morphologyEvidence,match.morphologyReview ? 'Doubtful Morpheus morphological association: ' + match.morphologyReview : ''].filter(Boolean).join(' · ');
    const gloss = sourcesOf(match).some((source) => /^hesychius$/i.test(source)) ? stringValue(match.gloss).trim() : '';
    const glossPreview = [...gloss].length > 240 ? [...gloss].slice(0,240).join('') + '…' : gloss;
    const homographKey = /\d$/.test(match.lemmaKey || '') ? match.lemmaKey : '';
    const hasDetails = analysis || details.length || note || homographKey || Number.isFinite(match.score);
    return '<article class="match-card" ' + (entryOptions.provenanceKind === 'doubtful' ? 'data-doubtful-offset' : 'data-match-offset') + '="' + index + '">' +
      '<div class="match-top"><div><div class="match-identity"><span class="match-rank" aria-label="Position ' + (index + 1) + '">#' + formatNumber(index + 1) + '</span><strong class="match-form">' + escapeHTML(match.form || match.greek || match.headword || match.lemma || '—') + '</strong>' +
      (match.phonetic ? '<span class="match-phonetic">' + escapeHTML(phoneticText(match.phonetic)) + '</span>' : '') + '</div>' +
      (match.lemma ? '<div class="match-lemma">Lemma: ' + escapeHTML(match.lemma) + '</div>' : '') + partsOfSpeechHTML(match) + '</div><div class="match-sources">' + sourcesHTML(match) + '</div></div>' +
      (glossPreview ? '<p class="match-gloss"><span>Hesychius gloss:</span> ' + escapeHTML(glossPreview) + '</p>' : '') +
      (matchRules.length ? '<div class="rule-tags">' + matchRules.map(ruleTag).join('') + '</div>' : '') +
      (hasRecoveryPaths && entryOptions.wordPath ? renderRecoveryProvenance(match,entryOptions.wordPath,entryOptions.provenanceKind || 'match',index) : '') +
      (hasDetails ? '<details class="match-detail"' + (expandDetails === true || index === 0 ? ' open' : '') + '><summary>Explanation &amp; morphology</summary><div class="match-detail-content">' +
        (analysis ? '<div class="analysis-text">' + escapeHTML(analysis) + '</div>' : '') +
        (homographKey ? '<p class="section-caption">Source homograph identifier: ' + escapeHTML(homographKey) + '</p>' : '') +
        (details.length ? '<ul class="rule-trace">' + details.map((rule) => '<li><strong>§' + escapeHTML(ruleNumber(rule)) + '</strong> ' + escapeHTML(rule.detail || rule.title) + '</li>').join('') + '</ul>' : '') +
        (note ? '<p class="section-caption">' + escapeHTML(note) + '</p>' : '') +
        (matchRules.length && Number.isFinite(match.score) ? '<div class="score-label">Rule cost: ' + escapeHTML(match.score) + ' · used for sorting, not a probability.</div>' : '') +
      '</div></details>' : '') + entryButtons(match,entryOptions) + '</article>';
  }

  function signLabel(sign) { return stringValue(sign.label || sign.transliteration || sign.name || sign.token || sign.id || '?'); }
  function signId(sign) {
    const id = stringValue(sign.id || sign.number || '');
    return id ? id.startsWith('*') ? id : '*' + id.padStart(2, '0') : '';
  }
  function isUnknown(sign) { return sign.category === 'unknown' || sign.unknown === true || sign.known === false || sign.certainty === 'unknown'; }

  function renderToken(sign) {
    if (typeof sign === 'string') sign = state.signs.find((item) => signLabel(item) === sign) || {label:sign};
    if (sign.category === 'missing') return '<div class="sign-token missing-token" title="' + escapeHTML(sign.note) + '"><span class="token-glyph" aria-hidden="true">□</span><span class="token-label">?</span><span class="token-id">Missing sign</span></div>';
    return '<div class="sign-token' + (isUnknown(sign) ? ' uncertain' : '') + '" title="' + escapeHTML(sign.note || asArray(sign.values).join(', ')) + '"><span class="token-glyph">' + escapeHTML(sign.glyph || '·') + '</span><span class="token-label">' + escapeHTML(signLabel(sign)) + '</span><span class="token-id">' + escapeHTML(signId(sign)) + (isUnknown(sign) ? ' · uncertain' : '') + '</span></div>';
  }

  const recoveryStatusLabels = {complete:'Complete check',partial:'Partial check',blocked:'No lexical check',cancelled:'Check cancelled',pending:'Not yet checked'};

  function recoveryView(path) {
    if (!state.recoveryViews.has(path)) state.recoveryViews.set(path,{selectedId:'',position:0,provenanceLimits:new Map()});
    return state.recoveryViews.get(path);
  }

  function recoveryOwner(path) {
    const ownerPath = path.split('-c')[0];
    const word = findResultWord(ownerPath);
    return word?.recovery ? {word,path:ownerPath} : null;
  }

  function insertionPositions(completion) {
    return [...new Set(asArray(completion?.insertionPositions).filter((position) => Number.isInteger(position) && position > 0))];
  }

  function restoredSpelling(completion,position) {
    const labels = asArray(completion?.tokens).length ? asArray(completion.tokens).map(signLabel) : stringValue(completion?.transliteration).split('-');
    return '<span class="restored-spelling" lang="en">' + labels.map((label,index) => index + 1 === position ? '<mark class="inserted-sign" title="Inserted written sign · position ' + position + '">' + escapeHTML(label) + '<span class="sr-only"> (inserted sign)</span></mark>' : escapeHTML(label)).join('<span class="spelling-join">-</span>') + '</span>';
  }

  function completionPositionLabel(completion) {
    const positions = insertionPositions(completion);
    return (positions.length === 1 ? 'position ' : 'positions ') + positions.map(formatNumber).join(', ') + ' in the restored spelling';
  }

  function renderRecoveryOverview(word,path) {
    const recovery = word.recovery, stats = recovery.statistics || {}, coverage = recovery.coverage || {};
    const counts = [['activeSignCount','Active candidate signs',coverage],['rawInsertionRoutes','Sign × position paths',stats],['uniqueCompletions','Distinct complete spellings',stats],['processedCompletions','Spellings examined',stats],['completedCompletions','Completed spelling checks',stats],['matchingCompletions','Spellings with lexical matches',stats]];
    const remaining = [['partialCompletions','partial'],['blockedCompletions','no lexical check'],['cancelledCompletions','cancelled'],['pendingCompletions','pending']].map(([key,label]) => formatNumber(stats[key] || 0) + ' ' + label).join(' · ');
    const omitted = asArray(coverage.omittedSigns);
    return '<section class="recovery-overview" data-recovery-status="' + escapeHTML(recovery.status) + '" aria-labelledby="recovery-overview-' + escapeHTML(path) + '"><div class="statistics-heading"><h4 id="recovery-overview-' + escapeHTML(path) + '">Restoration of one written sign · known position</h4><span class="statistics-status' + (recovery.status !== 'complete' ? ' partial' : '') + '">' + escapeHTML(recoveryStatusLabels[recovery.status] || recovery.status) + '</span></div><p class="recovery-condition">Each result depends on adding exactly one written sign. Compatibility with the rules and dictionaries does not confirm a historical restoration or constitute a translation or probability.</p><dl class="recovery-metrics">' + counts.map(([key,label,source]) => '<div><dt>' + label + '</dt><dd data-recovery-stat="' + key + '">' + formatNumber(source[key]) + '</dd></div>').join('') + '</dl><p class="recovery-progress">' + remaining + ' · ' + formatNumber(stats.deduplicatedMatches) + ' distinct form–lemma records · ' + formatNumber(stats.deduplicatedLemmas) + ' lemmas · ' + formatNumber(stats.matchPaths) + ' matching paths.</p>' + (recovery.status !== 'complete' ? '<p class="recovery-partial">Coverage is partial. Unchecked or partially checked spellings are not equivalent to spellings with no results.</p>' : '') + '<details class="recovery-coverage"><summary>Signs covered at the specified position</summary><p>' + formatNumber(coverage.standardSignCount) + ' signs with established values and ' + formatNumber(coverage.experimentalSignCount) + ' active hypothetical signs. ' + (coverage.experimental ? 'Experimental values are enabled.' : 'Experimental values are disabled.') + ' Completeness concerns the active signs and implemented rules.</p><p>Only the position of the isolated ? is examined. Positions are numbered from 1 in the completed spelling. Each active candidate sign replaces the same specified gap.</p><p>Active sign identifiers: ' + escapeHTML(asArray(coverage.activeSignIds).join(', ') || '—') + '.</p>' + (omitted.length ? '<h5>Signs outside the active check (' + formatNumber(omitted.length) + ')</h5><ul>' + omitted.map((entry) => '<li><strong>' + escapeHTML(signLabel(entry.sign || {})) + ' ' + escapeHTML(signId(entry.sign || {})) + '</strong> — ' + escapeHTML(entry.reason) + '</li>').join('') + '</ul>' : '') + '</details></section>' + renderStatistics(stats.work || word.statistics,false,'recovery');
  }

  function renderCompletionDetail(word,path) {
    const completions = asArray(word.recovery?.completions), view = recoveryView(path);
    const index = completions.findIndex((completion) => completion.id === view.selectedId), completion = completions[index];
    if (!completion) return '<p class="recovery-choice-empty">Select a complete spelling to inspect its signs, diagram and any clitic segmentation. The original input remains <strong>' + escapeHTML(word.input || word.transliteration) + '</strong>.</p>';
    const positions = insertionPositions(completion);
    const position = positions.includes(view.position) ? view.position : positions[0];
    const completionPath = path + '-c' + index;
    const tokens = asArray(completion.tokens);
    const segments = asArray(completion.segments);
    return '<div class="completion-detail" data-recovery-id="' + escapeHTML(completion.id) + '"><div class="completion-heading"><div><span class="subtle-label">HYPOTHETICAL COMPLETE SPELLING</span><h5>' + restoredSpelling(completion,position) + '</h5></div><span class="statistics-status' + (completion.status !== 'complete' ? ' partial' : '') + '">' + escapeHTML(recoveryStatusLabels[completion.status] || completion.status) + '</span></div><p>Insertion <strong>' + escapeHTML(signLabel(completion.insertedSign || {})) + ' ' + escapeHTML(signId(completion.insertedSign || {})) + '</strong> · ' + escapeHTML(completionPositionLabel(completion)) + '. ' + formatNumber(completion.totalMatches) + ' compatible records · ' + formatNumber(completion.totalLemmas) + ' lemmas.</p>' + '<div class="sign-sequence">' + tokens.map((sign,tokenIndex) => '<div class="completion-token' + (tokenIndex + 1 === position ? ' added' : '') + '">' + renderToken(sign) + (tokenIndex + 1 === position ? '<span class="added-token-label">Insertion · ' + position + '</span>' : '') + '</div>').join('<span class="token-join" aria-hidden="true">–</span>') + '</div>' + warningHTML(completion.warnings) + (completion.diagram ? renderDiagram(completion.diagram,completion.transliteration,completionPath,position) : '<p class="diagram-unavailable">No diagram for this spelling is available in the analysis data.</p>') + (completion.statistics ? '<details class="completion-statistics"><summary>Lexical check of this complete spelling</summary>' + renderStatistics(completion.statistics) + '</details>' : '') + (segments.length ? '<details class="segmentation"><summary>Clitic segmentation of this spelling — rule 9</summary><p>The segmentation applies only to the spelling ' + escapeHTML(completion.transliteration) + '. Segment checks are recorded separately and are not added to the whole-word totals.</p><div class="segmentation-parts">' + segments.map((segment,partIndex) => renderWord(segment,partIndex,true,completionPath + '-s' + partIndex)).join('') + '</div></details>' : '') + '</div>';
  }

  function renderRecoveryExplorer(word,path) {
    const view = recoveryView(path), completions = asArray(word.recovery?.completions);
    return '<section class="recovery-explorer" id="recovery-explorer-' + escapeHTML(path) + '" aria-labelledby="recovery-title-' + escapeHTML(path) + '"><h5 id="recovery-title-' + escapeHTML(path) + '">Inspect complete spelling and diagram</h5><p>The lemmas below collect all compatible forms from all restorations. This selection only changes the spelling and diagram being inspected.</p><div class="completion-picker"><label for="recovery-select-' + escapeHTML(path) + '">Complete spelling to inspect</label><select id="recovery-select-' + escapeHTML(path) + '" data-recovery-select="' + escapeHTML(path) + '"><option value="">Choose from ' + formatNumber(completions.length) + ' spellings…</option>' + completions.map((completion) => '<option value="' + escapeHTML(completion.id) + '"' + (completion.id === view.selectedId ? ' selected' : '') + '>' + escapeHTML(completion.transliteration) + ' · ' + escapeHTML(signId(completion.insertedSign || {})) + ' · ' + escapeHTML(completionPositionLabel(completion)) + ' · ' + formatNumber(completion.totalMatches) + ' matches' + (completion.status !== 'complete' ? ' · ' + escapeHTML(recoveryStatusLabels[completion.status] || completion.status) : '') + '</option>').join('') + '</select><button type="button" class="button secondary compact" data-recovery-reset="' + escapeHTML(path) + '"' + (!view.selectedId ? ' disabled' : '') + '>Clear selection</button></div><div id="recovery-detail-' + escapeHTML(path) + '" aria-live="polite">' + renderCompletionDetail(word,path) + '</div></section>';
  }

  function selectCompletion(path,id,position = 0,scroll = false) {
    const owner = recoveryOwner(path);
    if (!owner || (id && !asArray(owner.word.recovery.completions).some((completion) => completion.id === id))) return;
    const view = recoveryView(owner.path);
    view.selectedId = id; view.position = Number(position);
    const select = $('recovery-select-' + owner.path), detail = $('recovery-detail-' + owner.path);
    if (!select || !detail) return;
    select.value = id;
    detail.innerHTML = renderCompletionDetail(owner.word,owner.path);
    $('recovery-explorer-' + owner.path).querySelector('[data-recovery-reset]').disabled = !id;
    updateActionState();
    if (scroll) { select.focus({preventScroll:true}); select.scrollIntoView({block:'start',behavior:window.matchMedia('(prefers-reduced-motion: reduce)').matches ? 'instant' : 'smooth'}); }
  }

  function renderRecoveryPath(item,path) {
    const positions = insertionPositions(item), pathRules = asArray(item.rules), owner = recoveryOwner(path);
    return '<article class="recovery-path" data-recovery-id="' + escapeHTML(item.recoveryId) + '"><div class="recovery-path-heading">' + positions.map((position) => '<span>' + restoredSpelling(item,position) + '<small>position ' + position + '</small></span>').join('') + '</div><p>Inserted ' + escapeHTML(signLabel(item.insertedSign || {})) + ' ' + escapeHTML(signId(item.insertedSign || {})) + ' · ' + escapeHTML(completionPositionLabel(item)) + (isUnknown(item.insertedSign || {}) ? ' · hypothetical sign value' : '') + '.</p>' + (pathRules.length ? '<div class="rule-tags">' + pathRules.map(ruleTag).join('') + '</div><ul class="rule-trace">' + pathRules.filter((rule) => rule && typeof rule === 'object' && (rule.detail || rule.title)).map((rule) => '<li><strong>§' + escapeHTML(ruleNumber(rule)) + '</strong> ' + escapeHTML(rule.detail || rule.title) + '</li>').join('') + '</ul>' : '<p>No additional rules were recorded for this path.</p>') + (Number.isFinite(item.score) ? '<p class="score-label">Cost of this path: ' + escapeHTML(item.score) + ' · sorting criterion, not probability.</p>' : '') + (owner ? '<button type="button" class="text-button" data-inspect-completion="' + escapeHTML(owner.path) + '" data-recovery-id="' + escapeHTML(item.recoveryId) + '">View spelling &amp; diagram ↑</button>' : '') + '</article>';
  }

  function renderRecoveryProvenance(value,path,kind,offset) {
    const paths = asArray(value.recoveryPaths);
    if (!paths.length) return '';
    const unique = [...new Map(paths.map((item) => [item.recoveryId,item])).values()];
    return '<details class="recovery-provenance" data-provenance-path="' + escapeHTML(path) + '" data-provenance-kind="' + kind + '" data-provenance-offset="' + offset + '"><summary>Restorations supporting this form · ' + formatNumber(unique.length) + ' spellings / ' + formatNumber(paths.length) + ' rule paths<span class="recovery-provenance-preview">' + unique.slice(0,3).map((item) => restoredSpelling(item,insertionPositions(item)[0])).join(' · ') + (unique.length > 3 ? ' · +' + formatNumber(unique.length - 3) : '') + '</span></summary><div class="recovery-provenance-body"></div></details>';
  }

  function hydrateRecoveryProvenance(details,more = false) {
    const path = details.dataset.provenancePath, offset = Number(details.dataset.provenanceOffset), word = findResultWord(path);
    if (!word) return;
    const kind = details.dataset.provenanceKind;
    const value = kind === 'form' ? findGroupedForm(word,offset)?.form : kind === 'doubtful' ? asArray(word.doubtfulMatches)[offset] : detailCache(word,path).matches.get(offset);
    const paths = asArray(value?.recoveryPaths), view = recoveryView(path), key = kind + ':' + offset;
    const limit = (view.provenanceLimits.get(key) || 12) + (more ? 12 : 0);
    view.provenanceLimits.set(key,limit);
    const body = details.querySelector(':scope > .recovery-provenance-body');
    if (body) body.innerHTML = '<p class="recovery-path-scope">Each rule sequence below applies only to its complete spelling. Showing ' + formatNumber(Math.min(limit,paths.length)) + ' of ' + formatNumber(paths.length) + ' paths.</p>' + paths.slice(0,limit).map((item) => renderRecoveryPath(item,path)).join('') + (paths.length > limit ? '<button type="button" class="button secondary compact" data-provenance-more>More paths</button>' : '');
  }

  function renderPhonetic(option) {
    if (typeof option === 'string') option = {phonetic:option};
    const note = stringValue(option.note);
    const documented = option.kind === 'documented' || option.documented || /example|documented|file|Rules|παράδειγμα|τεκμηριωμέν|αρχείο/i.test(note);
    return '<div class="phonetic-option' + (documented ? ' documented' : '') + '"><strong>' + escapeHTML(phoneticText(option.phonetic || option.value)) + '</strong>' +
      (option.greek ? '<div class="phonetic-greek">' + escapeHTML(option.greek) + '</div>' : '') +
      (note ? '<small>' + escapeHTML(note) + '</small>' : '') +
      (asArray(option.rules).length ? '<div class="rule-tags">' + asArray(option.rules).map(ruleTag).join('') + '</div>' : '') + '</div>';
  }

  function normalizePhoneticSearch(value) {
    return stringValue(value).normalize('NFD').replace(/\u0345/g,'ι').replace(/\p{M}/gu,'').toLowerCase().replace(/ς/g,'σ').trim().replace(/^\/+|\/+$/g,'').trim();
  }

  function phoneticView(path) {
    if (!state.phoneticViews.has(path)) state.phoneticViews.set(path,{query:'',limit:12});
    return state.phoneticViews.get(path);
  }

  function filteredPhonetics(word,path) {
    const groups = asArray(word.matchedPhonetics);
    const query = normalizePhoneticSearch(phoneticView(path).query);
    return query ? groups.filter((group) => normalizePhoneticSearch(group.phonetic).startsWith(query) || asArray(group.greekForms).some((form) => normalizePhoneticSearch(form).includes(query))) : groups;
  }

  function phoneticSummary(word,path) {
    const view = phoneticView(path);
    const groups = filteredPhonetics(word,path);
    const shown = Math.min(view.limit,groups.length);
    const total = asArray(word.matchedPhonetics).length;
    return normalizePhoneticSearch(view.query) ? 'Showing ' + formatNumber(shown) + ' of ' + formatNumber(groups.length) + ' forms found out of ' + formatNumber(total) + '.' : 'Showing ' + formatNumber(shown) + ' of ' + formatNumber(total) + ' compatible phonetic forms.';
  }

  function renderMatchedPhonetic(group,path) {
    const offset = group.firstMatchOffset;
    const reachable = Number.isInteger(offset) && offset >= 0;
    return '<article class="matched-phonetic"><strong class="matched-phonetic-value">' + escapeHTML(phoneticText(group.phonetic)) + '</strong><div class="matched-greek-forms">' + asArray(group.greekForms).map((form) => '<span>' + escapeHTML(form) + '</span>').join('') + '</div><p>' + formatNumber(group.matchCount) + (group.matchCount === 1 ? ' lexical match' : ' lexical matches') + (reachable ? ' · first #' + formatNumber(offset + 1) : '') + '</p>' + (reachable ? '<button type="button" class="phonetic-jump" data-reveal-match="' + escapeHTML(path) + '" data-match-offset="' + offset + '" aria-controls="lemma-explorer-' + escapeHTML(path) + '"' + (isAnalysisBusy() || !state.ready ? ' disabled' : '') + '>View form within lemma</button>' : '') + '</article>';
  }

  function renderPhoneticGroups(word,path) {
    const groups = filteredPhonetics(word,path);
    return groups.length ? groups.slice(0,phoneticView(path).limit).map((group) => renderMatchedPhonetic(group,path)).join('') : '<p class="phonetic-no-hits">No form matches this search among the compatible forms of the term. Clear the field to restore the complete list.</p>';
  }

  function renderMatchedPhonetics(word,path) {
    const groups = asArray(word.matchedPhonetics);
    const title = '<h5 id="phonetic-title-' + escapeHTML(path) + '">Compatible dictionary phonetic forms</h5>';
    if (!groups.length) {
      const blocked = word.statistics && ['blocked','empty'].includes(word.statistics.status);
      return '<section class="phonetic-explorer empty-phonetic-explorer" id="phonetic-explorer-' + escapeHTML(path) + '" aria-labelledby="phonetic-title-' + escapeHTML(path) + '">' + title + '<p>' + (blocked ? 'No lexical check was performed for this term; there is no compatible-form list.' : 'No compatible dictionary phonetic forms were found with the active options.') + '</p></section>';
    }
    const view = phoneticView(path);
    const matches = filteredPhonetics(word,path);
    return '<section class="phonetic-explorer" id="phonetic-explorer-' + escapeHTML(path) + '" aria-labelledby="phonetic-title-' + escapeHTML(path) + '">' + title +
      '<p class="phonetic-scope" id="phonetic-help-' + escapeHTML(path) + '">Search covers all compatible forms from this check, independently of lexical result pages. Accents and breathings are ignored; counts, part-of-speech filters and exports are unchanged.</p>' +
      '<div class="phonetic-search"><label for="phonetic-filter-' + escapeHTML(path) + '">Find in all compatible forms</label><div><input type="search" id="phonetic-filter-' + escapeHTML(path) + '" data-phonetic-filter="' + escapeHTML(path) + '" aria-describedby="phonetic-help-' + escapeHTML(path) + ' phonetic-summary-' + escapeHTML(path) + '" placeholder="Greek form or start of phonetic form" spellcheck="false" autocomplete="off" value="' + escapeHTML(view.query) + '"><button type="button" class="button secondary" data-phonetic-reset="' + escapeHTML(path) + '"' + (!view.query ? ' disabled' : '') + '>Clear</button></div></div>' +
      '<p class="phonetic-summary" id="phonetic-summary-' + escapeHTML(path) + '" role="status">' + escapeHTML(phoneticSummary(word,path)) + '</p>' +
      '<p class="phonetic-navigation" id="phonetic-navigation-' + escapeHTML(path) + '" role="status" hidden></p><p class="notice error phonetic-error" id="phonetic-error-' + escapeHTML(path) + '" role="alert" hidden></p>' +
      '<div class="matched-phonetic-grid" id="phonetic-groups-' + escapeHTML(path) + '">' + renderPhoneticGroups(word,path) + '</div><div class="phonetic-more"><button type="button" class="button secondary" data-phonetic-more="' + escapeHTML(path) + '"' + (matches.length <= view.limit ? ' hidden' : '') + '>Show more</button></div></section>';
  }

  function refreshPhoneticExplorer(path) {
    const word = findResultWord(path);
    const groups = $('phonetic-groups-' + path);
    if (!word || !groups) return;
    groups.innerHTML = renderPhoneticGroups(word,path);
    $('phonetic-summary-' + path).textContent = phoneticSummary(word,path);
    const section = $('phonetic-explorer-' + path);
    section.querySelector('[data-phonetic-more]').hidden = filteredPhonetics(word,path).length <= phoneticView(path).limit;
    section.querySelector('[data-phonetic-reset]').disabled = !phoneticView(path).query;
  }

  function filterPhonetics(path,query) {
    const view = phoneticView(path);
    view.query = query; view.limit = 12;
    refreshPhoneticExplorer(path);
    if ($('phonetic-error-' + path)) showMessage('phonetic-error-' + path,'');
  }

  function lemmaView(path) {
    if (!state.lemmaViews.has(path)) {
      const first = asArray(findResultWord(path)?.lemmaGroups)[0];
      state.lemmaViews.set(path,{query:'',limit:paginationLimit(),open:new Set(first ? [first.id] : []),openForms:new Set(),loadingForms:new Map(),formErrors:new Map()});
    }
    return state.lemmaViews.get(path);
  }

  function filteredLemmas(word,path) {
    const query = normalizePhoneticSearch(lemmaView(path).query);
    return asArray(word.lemmaGroups).map((group,index) => ({group,index})).filter(({group}) => !query ||
      normalizePhoneticSearch(group.lemma).includes(query) || normalizePhoneticSearch(group.lemmaKey).includes(query) ||
      asArray(group.forms).some((form) => normalizePhoneticSearch(form.form).includes(query) || normalizePhoneticSearch(form.phonetic).includes(query)));
  }

  function lemmaSummary(word,path) {
    const selected = filteredLemmas(word,path);
    const shown = Math.min(lemmaView(path).limit,selected.length);
    const total = asArray(word.lemmaGroups).length;
    return 'Showing ' + formatNumber(shown) + ' of ' + formatNumber(selected.length) + ' lemmas' +
      (normalizePhoneticSearch(lemmaView(path).query) ? ' matching the search · total ' + formatNumber(total) + '.' : ' · ' + formatNumber(word.totalMatches) + ' compatible form–lemma records.') ;
  }

  function referenceOnlyGroups(groups) {
    return asArray(groups).map(({etymology,...group}) => group);
  }

  function referenceOnlyWord(word) {
    const result = {...word,lemmaGroups:referenceOnlyGroups(word.lemmaGroups)};
    if (word.segments) result.segments = asArray(word.segments).map(referenceOnlyWord);
    if (word.recovery) result.recovery = referenceOnlyRecovery(word.recovery);
    return result;
  }

  function referenceOnlyRecovery(recovery) {
    if (!recovery) return undefined;
    return {...recovery,completions:asArray(recovery.completions).map((completion) => ({...completion,...(completion.segments ? {segments:asArray(completion.segments).map(referenceOnlyWord)} : {})}))};
  }

  const recoveryCSVColumns = ['Restoration mode','Restoration identifier','Complete restored spelling','Inserted sign','Sign identifier','Insertion position (1-based)','Restoration check status','Sign coverage (JSON)','Restoration metrics (JSON)','Exact restoration rule path (JSON)','Complete spelling record (JSON)'];

  function recoveryCSVCells(recovery,item,completion) {
    if (!recovery && !item && !completion) return new Array(recoveryCSVColumns.length).fill('');
    const value = item || completion || {};
    return [recovery?.mode || 'known',value.recoveryId || value.id || '',value.transliteration || '',value.insertedSign ? signLabel(value.insertedSign) : '',value.insertedSign ? signId(value.insertedSign) : '',insertionPositions(value).join(' / '),completion?.status || recovery?.status || '',recovery ? JSON.stringify(recovery.coverage) : '',recovery ? JSON.stringify(recovery.statistics) : '',item ? JSON.stringify(item) : '',completion ? JSON.stringify({...completion,...(completion.segments ? {segments:asArray(completion.segments).map(referenceOnlyWord)} : {})}) : ''];
  }

  function formOffsets(form) {
    const values = asArray(form.matchOffsets).filter((offset) => Number.isInteger(offset) && offset >= 0);
    return values.length ? [...new Set(values)] : Number.isInteger(form.firstMatchOffset) && form.firstMatchOffset >= 0 ? [form.firstMatchOffset] : [];
  }

  function renderInlineMatchDetails(form,path) {
    const view = lemmaView(path), key = form.firstMatchOffset;
    const error = view.formErrors.get(key);
    if (error) return '<div class="notice error lemma-detail-error" role="alert"><p>' + escapeHTML(error) + '</p><button type="button" class="button secondary compact" data-lemma-details-retry="' + escapeHTML(path) + '" data-form-offset="' + key + '">Try again</button></div>';
    const word = findResultWord(path), cache = word && detailCache(word,path);
    const offsets = formOffsets(form);
    if (cache && offsets.length && offsets.every((offset) => cache.matches.has(offset))) {
      return offsets.map((offset) => renderMatch(cache.matches.get(offset),offset,true,{excludeSource:'LSJ',wordPath:path})).join('');
    }
    return '<p class="lemma-detail-loading" role="status"><span class="spinner" aria-hidden="true"></span>Loading rules and dictionary information…</p>';
  }

  function renderLemmaForm(form,path) {
    const offset = form.firstMatchOffset;
    const reachable = Number.isInteger(offset) && offset >= 0;
    const open = reachable && lemmaView(path).openForms.has(offset);
    return '<article class="lemma-form-row" data-lemma-form="' + escapeHTML(form.form) + '" data-form-offset="' + offset + '"><div class="lemma-form-identity"><strong>' + escapeHTML(form.form) + '</strong><span>' + escapeHTML(phoneticText(form.phonetic)) + '</span>' + partsOfSpeechHTML(form) + '</div>' +
      '<div class="lemma-form-description">' + (form.analysis ? '<p>' + escapeHTML(analysisText(form)) + '</p>' : '<p class="muted">No morphological analysis available.</p>') +
      '<div class="lemma-form-sources">' + sourcesHTML(form) + '</div></div>' +
      renderRecoveryProvenance(form,path,'form',offset) +
      (reachable ? '<details class="lemma-form-detail" data-form-path="' + escapeHTML(path) + '" data-form-offset="' + offset + '"' + (open ? ' open' : '') + '><summary>Rules, glosses &amp; lexical sources</summary><div class="lemma-form-detail-content">' + (open ? renderInlineMatchDetails(form,path) : '') + '</div></details>' : '') + '</article>';
  }

  function renderLemmaBody(group,path) {
    return '<section class="lemma-forms" aria-label="Compatible forms of the lemma"><div class="lemma-subheading"><h6>Compatible forms <span>(' + formatNumber(asArray(group.forms).length) + ')</span></h6></div><div class="lemma-form-list">' + asArray(group.forms).map((form) => renderLemmaForm(form,path)).join('') + '</div></section>' +
      '<details class="lemma-source-details"><summary>Lemma identity and lexical sources</summary>' +
      (group.lemmaKey ? '<p>Source lemma key: <code>' + escapeHTML(group.lemmaKey) + '</code></p>' : '') +
      '<p>Homonyms and separately recorded dictionary entries remain distinct.</p>' + entryButtons(group,{excludeSource:'LSJ'}) + '</details>';
  }

  function renderLemmaGroup(group,path,index,forceOpen = false) {
    const open = forceOpen || lemmaView(path).open.has(group.id);
    const forms = asArray(group.forms);
    return '<details class="lemma-group" data-lemma-path="' + escapeHTML(path) + '" data-lemma-index="' + index + '" data-lemma-id="' + escapeHTML(group.id) + '"' + (open ? ' open' : '') + '><summary><span class="lemma-group-identity"><strong class="lemma-title">' + escapeHTML(group.lemma || 'No recorded lemma') + (asArray(group.entryReferences).some(e => e.source === 'LSJ') && /[0-9]+$/.test(group.lemmaKey || '') ? ' <small>(' + escapeHTML(group.lemmaKey.match(/[0-9]+$/)[0]) + ')</small>' : '') + '</strong>' + entryButtons(group,{onlySource:'LSJ',inline:true}) + '<span class="lemma-group-sources">' + sourcesHTML(group) + '</span><span class="lemma-group-count">' + formatNumber(forms.length) + ' ' + (forms.length === 1 ? 'compatible form' : 'compatible forms') + '</span></span><span class="lemma-form-preview">' + forms.slice(0,6).map((form) => '<span>' + escapeHTML(form.form) + '</span>').join('') + (forms.length > 6 ? '<small>and ' + formatNumber(forms.length - 6) + ' more</small>' : '') + '</span></summary><div class="lemma-group-body">' + (open ? renderLemmaBody(group,path) : '') + '</div></details>';
  }

  function renderLemmaGroups(word,path) {
    const selected = filteredLemmas(word,path);
    return selected.length ? selected.slice(0,lemmaView(path).limit).map(({group,index}) => renderLemmaGroup(group,path,index,selected.length === 1)).join('') : '<p class="lemma-no-hits">No lemma or compatible form matches this search. Clear the field to display all lemmas again.</p>';
  }

  function renderLemmaExplorer(word,path) {
    const groups = asArray(word.lemmaGroups);
    const title = '<h4 id="lemma-title-' + escapeHTML(path) + '">Results by lemma</h4>';
    if (!groups.length && !asArray(word.doubtfulMatches).length) return '<section class="lemma-explorer empty-lemma-explorer" id="lemma-explorer-' + escapeHTML(path) + '" aria-labelledby="lemma-title-' + escapeHTML(path) + '">' + title + '<p>' + (word.statistics && ['blocked','empty'].includes(word.statistics.status) ? 'No lexical check was performed for this term.' : 'No compatible form–lemma records to group with the active options.') + '</p></section>';
    const view = lemmaView(path);
    return '<section class="lemma-explorer" id="lemma-explorer-' + escapeHTML(path) + '" aria-labelledby="lemma-title-' + escapeHTML(path) + '"><div class="lemma-explorer-heading">' + title + '<div class="lemma-export-actions"><button type="button" class="button secondary compact" data-export-lemmas="' + escapeHTML(path) + '" data-format="csv">CSV by lemma</button><button type="button" class="button secondary compact" data-export-lemmas="' + escapeHTML(path) + '" data-format="json">JSON by lemma</button></div></div>' +
      '<p class="lemma-scope" id="lemma-help-' + escapeHTML(path) + '">Open a lemma to see all its compatible forms, morphology, parts of speech and sources. Rules, glosses and complete lexical records are in each form’s details.</p>' +
      '<div class="lemma-search"><label for="lemma-filter-' + escapeHTML(path) + '">Find lemma or compatible form</label><div><input id="lemma-filter-' + escapeHTML(path) + '" type="search" data-lemma-filter="' + escapeHTML(path) + '" placeholder="e.g. αἶκλον or ἀγρός" value="' + escapeHTML(view.query) + '" aria-describedby="lemma-help-' + escapeHTML(path) + ' lemma-summary-' + escapeHTML(path) + '" spellcheck="false" autocomplete="off"><button type="button" class="button secondary" data-lemma-reset="' + escapeHTML(path) + '"' + (!view.query ? ' disabled' : '') + '>Clear</button></div></div>' +
      '<p class="lemma-summary" id="lemma-summary-' + escapeHTML(path) + '" role="status">' + escapeHTML(lemmaSummary(word,path)) + '</p><p class="lemma-navigation" id="lemma-navigation-' + escapeHTML(path) + '" role="status" hidden></p><p class="notice error lemma-navigation-error" id="lemma-error-' + escapeHTML(path) + '" role="alert" hidden></p><div class="lemma-groups" id="lemma-groups-' + escapeHTML(path) + '">' + renderLemmaGroups(word,path) + '</div>' +
      '<div class="lemma-more"><button type="button" class="button secondary" data-lemma-more="' + escapeHTML(path) + '"' + (filteredLemmas(word,path).length <= view.limit ? ' hidden' : '') + '>Show more lemmas</button></div>' +
      '<p class="lemma-export-note">Lemma exports include all groups for the term and separate doubtful records, regardless of search or pagination.</p></section>';
  }

  function refreshLemmaExplorer(path) {
    const word = findResultWord(path), list = $('lemma-groups-' + path);
    if (!word || !list) return;
    list.innerHTML = renderLemmaGroups(word,path);
    $('lemma-summary-' + path).textContent = lemmaSummary(word,path);
    const section = $('lemma-explorer-' + path);
    section.querySelector('[data-lemma-more]').hidden = filteredLemmas(word,path).length <= lemmaView(path).limit;
    section.querySelector('[data-lemma-reset]').disabled = !lemmaView(path).query;
    updateActionState();
  }

  function filterLemmas(path,query) {
    const view = lemmaView(path);
    view.query = query; view.limit = paginationLimit();
    refreshLemmaExplorer(path);
  }

  function exportLemmas(path,format) {
    if (isAnalysisBusy()) return;
    const word = findResultWord(path);
    if (!word) return;
    const groups = referenceOnlyGroups(word.lemmaGroups), scope = analysisScope();
    const filename = stringValue(word.transliteration || word.input).replace(/[^\p{L}\p{N}_-]/gu,'-').slice(0,80) || 'term';
    if (format === 'json') {
      const payload = {application:'LexiB',version:state.meta && state.meta.appVersion,exportedAt:new Date().toISOString(),exportScope:'all_lemma_groups_for_term',morphologyReviewScope:'doubtfulMatches_are_separate_from_primary_groups',analysisScope:scope,request:state.request,term:{input:word.input,transliteration:word.transliteration,path,isSegment:path.includes('-s')},totalLemmas:groups.length,totalMatches:word.totalMatches,lemmaGroups:groups,doubtfulMatches:asArray(word.doubtfulMatches),recovery:referenceOnlyRecovery(word.recovery)};
      download('lexib-lemmas-' + filename + '.json',JSON.stringify(payload,null,2),'application/json;charset=utf-8');
    } else {
      const rows = [['Input','Transliteration','Lemma group','Lemma','Lemma key','Compatible form','Phonetic form','Morphology','Parts of speech of form','Form sources','Compatible lemma forms','Compatible lemma records','Filter code','Parts of speech of analysis','Result scope',...recoveryCSVColumns]];
      for (const group of groups) {
        for (const form of asArray(group.forms)) {
          const paths = asArray(form.recoveryPaths);
          for (const item of paths.length ? paths : [null]) rows.push([word.input,word.transliteration,group.id,group.lemma,group.lemmaKey,form.form,phoneticText(form.phonetic),analysisText(form),asArray(form.partsOfSpeech).join(' / '),sourcesOf(form).map(sourceLabel).join(' / '),asArray(group.forms).length,group.matchCount,scope.partOfSpeech,scope.label,path.includes('-s') ? 'Hypothetical clitic segment' : 'Original term',...recoveryCSVCells(null,item,null)]);
        }
      }
      for (const match of asArray(word.doubtfulMatches)) {
        const paths = asArray(match.recoveryPaths);
        for (const item of paths.length ? paths : [null]) rows.push([word.input,word.transliteration,'',match.lemma,match.lemmaKey,match.form,phoneticText(match.phonetic),[analysisText(match),match.morphologyReview].join(' · '),asArray(match.partsOfSpeech).join(' / '),sourcesOf(match).map(sourceLabel).join(' / '),'','',scope.partOfSpeech,scope.label,'Doubtful Morpheus morphological association',...recoveryCSVCells(null,item,null)]);
      }
      if (word.recovery) for (const completion of asArray(word.recovery.completions)) {
        const row = new Array(15).fill(''); row[0] = word.input; row[1] = word.transliteration; row[14] = 'Complete restoration spelling record';
        rows.push([...row,...recoveryCSVCells(word.recovery,null,completion)]);
      }
      download('lexib-lemmas-' + filename + '.csv','\uFEFF' + rows.map((row) => row.map(csvCell).join(';')).join('\r\n'),'text/csv;charset=utf-8');
    }
    toast('Export of all ' + formatNumber(groups.length) + ' lemmas for this term is ready.');
  }

  const statisticsStatus = {
    complete:'Check complete',
    partial:'Partial check',
    cancelled:'Check cancelled',
    blocked:'No lexical check performed',
    empty:'No input to check'
  };

  function aggregateStatus(stats) {
    if (!stats || !Number(stats.terms)) return 'empty';
    if (Number(stats.cancelledTerms) > 0) return 'cancelled';
    if (Number(stats.blockedTerms) === Number(stats.terms)) return 'blocked';
    return Number(stats.partialTerms) > 0 || Number(stats.blockedTerms) > 0 ? 'partial' : 'complete';
  }

  function renderStatistics(stats, aggregate = false, context = '') {
    if (!stats || typeof stats !== 'object') return '';
    const status = aggregate ? aggregateStatus(stats) : stats.status;
    const inactive = status === 'blocked' || status === 'empty';
    const count = (key) => inactive ? '—' : formatNumber(stats[key]);
    const title = context === 'recovery' ? 'Lexical work across complete spellings' : aggregate ? 'Check totals by original term' : 'Computations and checks';
    const labels = aggregate ? ['Phonetic form computations','Greek word checks','Greek word matches'] : ['Phonetic forms computed','Greek words checked','Compatible Greek words'];
    const metrics = ['computedForms','checkedWords','matchedWords'].map((key, index) => '<div class="analysis-metric"><dt>' + labels[index] + '</dt><dd data-stat="' + key + '">' + count(key) + '</dd></div>').join('');
    const scope = context === 'recovery' ? 'Work totals by complete spelling: the same dictionary word may be checked and counted in several restorations. Distinct records and lemmas after merging are shown in the restoration metrics above. Clitic segment checks are recorded separately.' : aggregate ? 'Totals by original term: a word may be counted again in another term. For restored terms, work is summed across complete spellings; compatible Greek words are counted once per original term after merging. Clitic segmentations are shown and counted separately.' : 'Phonetic forms refer to candidate dictionary words, not every theoretical combination in the diagram. Each distinct Greek spelling is counted once here, even with multiple lemmas; accent variants are counted separately.';
    const detailItems = [
      ['candidateEntries','Candidate records before part-of-speech filtering'],
      ['excludedEntries','Records excluded by filter'],
      ['unclassifiedEntries','Candidate records without a part-of-speech classification'],
      ['checkedEntries','Lexical records checked'],
      ['matchedEntries','Compatible form–lemma records'],
      ['doubtfulEntries','Separate doubtful Morpheus records'],
      ...(!aggregate ? [['matchedForms','Compatible phonetic forms'],['searchKeys','Search keys']] : [])
    ].filter(([key]) => stats[key] != null);
    const details = !inactive && detailItems.length ? '<details class="statistics-details"><summary>Detailed metrics</summary><dl>' + detailItems.map(([key, label]) => '<div><dt>' + label + '</dt><dd data-stat="' + key + '">' + formatNumber(stats[key]) + '</dd></div>').join('') + '</dl><p>' + (stats.candidateEntries != null ? 'Primary metrics concern records passing the active filter. Unclassified records are a subset of candidates, not additional records. ' : '') + (context === 'recovery' ? 'Each complete spelling contributes its own work and matches, even when forms or lemmas occur in another restoration. Distinct merged matches are counted separately above. ' : 'Records from different lemmas or sources are checked separately; compatible records of the same form/lemma are merged. Compatible-result counts cover all lemmas and forms. ') + 'Reconstruction examples and simple sign readings are not counted as candidate dictionary phonetic forms.</p></details>' : '';
    const progress = aggregate ? '<span class="statistics-progress">' + formatNumber(stats.terms) + ' terms · ' + formatNumber(stats.completedTerms) + ' complete · ' + formatNumber(stats.partialTerms) + ' partial · ' + formatNumber(stats.blockedTerms) + ' unchecked' + (Number(stats.cancelledTerms) ? ' · ' + formatNumber(stats.cancelledTerms) + ' cancelled' : '') + '</span>' : '';
    const statusNote = status === 'blocked' ? 'Dashes mean the check was not performed, not a completed search with no results.' : status === 'empty' ? 'There was no content from which to compute and check candidate forms.' : ['partial','cancelled'].includes(status) ? 'Counts refer to the completed portion of the check. See the analysis notices.' : '';
    return '<section class="analysis-statistics' + (aggregate ? ' aggregate-statistics' : '') + '" data-statistics-scope="' + (aggregate ? 'aggregate' : 'term') + '" data-statistics-status="' + escapeHTML(status || '') + '" aria-label="' + title + '"><div class="statistics-heading"><h4>' + title + '</h4><span class="statistics-status ' + (inactive ? 'inactive' : ['partial','cancelled'].includes(status) ? 'partial' : '') + '">' + escapeHTML(statisticsStatus[status] || 'Check details') + '</span></div>' + progress + '<dl class="analysis-metrics">' + metrics + '</dl>' + (statusNote ? '<p class="statistics-status-note">' + statusNote + '</p>' : '') + '<p class="statistics-scope">' + scope + '</p>' + details + '</section>';
  }

  function wrapDiagramValues(values, maxLength = 14) {
    const lines = [];
    let line = '';
    asArray(values).forEach((value) => {
      const token = stringValue(value);
      if (!token) return;
      if (line && [...line + ' ' + token].length > maxLength) { lines.push(line); line = token; }
      else line += (line ? ' ' : '') + token;
    });
    if (line) lines.push(line);
    return lines.length ? lines : ['—'];
  }

  function diagramDescription(diagram, term) {
    const slots = asArray(diagram.slots);
    const slotText = slots.map((slot) => stringValue(slot.label) + ': ' + (asArray(slot.values).map(stringValue).join(', ') || 'no established value') + (slot.optional ? ' (optional)' : '') + (asArray(slot.greek).length ? '. Greek: ' + asArray(slot.greek).map(stringValue).join(', ') : '') + (slot.note ? '. ' + stringValue(slot.note) : '')).join('; ');
    const groupText = asArray(diagram.groups).map((group) => stringValue(group.label) + ': positions ' + (Number(group.start) + 1) + '–' + (Number(group.end) + 1)).join('; ');
    return ['Diagram for ' + term,slotText,groupText,...asArray(diagram.notes).map(textOf)].filter(Boolean).join('. ');
  }

  function buildDiagramSVG(diagram, term, id) {
    const slots = asArray(diagram.slots);
    if (!slots.length) return '';
    const gap = 12, margin = 20, top = 54;
    let cursor = margin;
    const layout = slots.map((slot) => {
      const lines = wrapDiagramValues(slot.values);
      if (slot.auxiliary) lines.push("vᵦ → ∅ *");
      const greekLines = asArray(slot.greek).length ? wrapDiagramValues(slot.greek, 18) : [];
      const longest = Math.max(...lines.map((line) => [...line].length), ...greekLines.map((line) => [...line].length * .85), 1);
      const width = Math.min(290, Math.max(142, longest * 11 + 34, [...stringValue(slot.label)].length * 27 + 28));
      const contentHeight = 110 + lines.length * 27 + (greekLines.length ? 32 + greekLines.length * 23 : 0);
      const result = {slot, lines, greekLines, contentHeight, width, x:cursor}; cursor += width + gap; return result;
    });
    const width = cursor - gap + margin;
    const boxHeight = Math.max(158, ...layout.map((item) => item.contentHeight));
    const lanes = [];
    const groups = asArray(diagram.groups).filter((group) => Number.isInteger(group.start) && Number.isInteger(group.end) && group.start >= 0 && group.end >= group.start && group.end < slots.length).map((group) => {
      const left = layout[group.start].x, right = layout[group.end].x + layout[group.end].width;
      let lane = 0;
      while (lanes[lane] != null && left < lanes[lane] + 12) lane++;
      lanes[lane] = right;
      return {...group,left,right,lane};
    });
    const optionalLabels = slots.filter((slot) => slot.optional).map((slot) => stringValue(slot.label)).filter(Boolean);
    const caption = [optionalLabels.length ? "S / X / Y: conditional options" : "", slots.some(slot => slot.auxiliary) ? "* vᵦ: auxiliary only when permitted by rule" : ""].filter(Boolean).join(" · ");
    const captionLines = [caption, slots.some(slot => asArray(slot.greek).includes('ωι')) ? 'ωι: word-final only; Y = ∅.' : ''].filter(Boolean);
    const captionY = top + boxHeight + (lanes.length ? lanes.length * 64 + 36 : 35);
    const height = captionY + captionLines.length * 24 + 8;
    const title = 'Phonetic positions — ' + term;
    const text = (x, y, value, size, maximum, weight = '400', fill = '#243431') => {
      const estimate = [...stringValue(value)].length * size * .62;
      const fit = maximum && estimate > maximum ? ' textLength="' + maximum + '" lengthAdjust="spacingAndGlyphs"' : '';
      return '<text x="' + x + '" y="' + y + '" text-anchor="middle" font-size="' + size + '" font-weight="' + weight + '" fill="' + fill + '"' + fit + '>' + escapeXML(value) + '</text>';
    };
    const boxes = layout.map(({slot,lines,greekLines,width:boxWidth,x}) => {
      const fill = slot.inserted ? '#fcf0ce' : slot.kind === 'unknown' ? '#f3eee6' : '#eff0f2';
      const stroke = slot.inserted ? '#b58c40' : slot.kind === 'unknown' ? '#b5a68e' : '#9da7af';
      const rulesText = asArray(slot.rules).map((rule) => 'rule ' + ruleNumber(rule)).join(', ');
      const tooltip = [slot.inserted ? 'Inserted written sign' : '',slot.label,asArray(slot.values).map(stringValue).join(', '),greekLines.length ? 'Greek: ' + asArray(slot.greek).map(stringValue).join(', ') : '',slot.note,rulesText].filter(Boolean).join(' — ');
      const greekY = top + 115 + lines.length * 27 + 8;
      const greek = greekLines.length ? text(x + boxWidth / 2,greekY,'Greek',14,boxWidth - 24,'600','#52605b') + greekLines.map((line,index) => text(x + boxWidth / 2,greekY + 25 + index * 23,line,20,boxWidth - 24,'400','#344d42')).join('') : '';
      return '<g><title>' + escapeXML(tooltip) + '</title><rect x="' + x + '" y="' + top + '" width="' + boxWidth + '" height="' + boxHeight + '" rx="17" fill="' + fill + '" stroke="' + stroke + '" stroke-width="2.5"/>' + text(x + boxWidth / 2,top + 59,slot.label,40,boxWidth - 24,'700','#111713') + lines.map((line,lineIndex) => text(x + boxWidth / 2,top + 115 + lineIndex * 27,line,23,boxWidth - 24)).join('') + greek + '</g>';
    }).join('');
    const brackets = groups.map((group) => {
      const y = top + boxHeight + 20 + group.lane * 64;
      return '<path d="M ' + group.left + ' ' + y + ' v 17 H ' + group.right + ' v -17" fill="none" stroke="' + (group.inserted ? '#b58c40' : '#677784') + '" stroke-width="2.5"/>' + text((group.left + group.right) / 2,y + 48,(group.inserted ? '+ ' : '') + group.label,27,group.right - group.left,'650',group.inserted ? '#7a5826' : '#172a25');
    }).join('');
    return '<svg xmlns="http://www.w3.org/2000/svg" width="' + width + '" height="' + height + '" viewBox="0 0 ' + width + ' ' + height + '" role="img" aria-labelledby="' + escapeXML(id) + '-title ' + escapeXML(id) + '-desc" font-family="Segoe UI, Arial, sans-serif"><title id="' + escapeXML(id) + '-title">' + escapeXML(title) + '</title><desc id="' + escapeXML(id) + '-desc">' + escapeXML(diagramDescription(diagram,term)) + '</desc><rect width="' + width + '" height="' + height + '" fill="#fffefa"/>' + text(width / 2,33,title,22,width - margin * 2,'650','#243431') + boxes + brackets + captionLines.map((line,index) => text(width / 2,captionY + index * 24,line,16,width - margin * 2,'400','#52605b')).join('') + '</svg>';
  }

  function renderDiagram(diagram, term, path,insertedPosition = 0) {
    if (!diagram || typeof diagram !== 'object') return '';
    const insertedGroup = asArray(diagram.groups)[insertedPosition - 1];
    if (insertedGroup) diagram = {...diagram,slots:asArray(diagram.slots).map((slot,index) => ({...slot,inserted:index >= insertedGroup.start && index <= insertedGroup.end})),groups:asArray(diagram.groups).map((group,index) => ({...group,inserted:index + 1 === insertedPosition})),notes:[...asArray(diagram.notes),'The colored boxes and bracket “+ ' + insertedGroup.label + '” belong to the hypothetically inserted sign at position ' + insertedPosition + '.']};
    const slots = asArray(diagram.slots);
    const notes = asArray(diagram.notes).map(textOf).filter(Boolean);
    if (!slots.length) return '<div class="diagram-unavailable">' + escapeHTML(diagram.status === 'empty' ? 'No sign sequence is available for a diagram.' : 'No position diagram is available for this term.') + (notes.length ? '<p>' + notes.map(escapeHTML).join(' ') + '</p>' : '') + '</div>';
    const id = 'diagram-' + path;
    const svg = buildDiagramSVG(diagram,term,id);
    state.diagramExports.set(path,{svg,term});
    const flag = (diagram.status === 'experimental' ? '<span class="badge experimental">Hypothetical values</span>' : diagram.status === 'blocked' ? '<span class="badge experimental">Incomplete phonetic analysis</span>' : '') + (insertedGroup ? '<span class="badge inserted-diagram-badge">Insertion ' + escapeHTML(insertedGroup.label) + ' · position ' + insertedPosition + '</span>' : '');
    const equivalent = slots.map((slot) => {
      const greek = asArray(slot.greek).length ? '<span class="diagram-slot-greek">Greek: ' + escapeHTML(asArray(slot.greek).map(stringValue).join(', ')) + '</span>' : '';
      return '<li><strong>' + escapeHTML(slot.label) + '</strong> — ' + escapeHTML(asArray(slot.values).map(stringValue).join(', ') || 'no established value') + (slot.optional ? ' <span class="muted">(optional)</span>' : '') + (slot.auxiliary ? ' <span class="muted">(possible auxiliary vᵦ)</span>' : '') + greek + (slot.note ? '<span class="diagram-slot-note">' + escapeHTML(slot.note) + '</span>' : '') + (asArray(slot.rules).length ? '<div class="rule-tags">' + asArray(slot.rules).map(ruleTag).join('') + '</div>' : '') + '</li>';
    }).join('');
    return '<figure class="phonetic-diagram"><div class="diagram-heading"><h5>Phonetic position diagram</h5><div>' + flag + '<button type="button" class="button secondary compact" data-export-diagram="' + escapeHTML(path) + '" aria-label="Save diagram ' + escapeHTML(term) + ' as SVG">SVG ↓</button></div></div><div class="diagram-scroll' + (slots.length >= 6 && slots.length <= 7 ? ' compact-diagram' : '') + '" tabindex="0" role="region" aria-label="Diagram ' + escapeHTML(term) + '· horizontal scrolling when needed">' + svg + '</div><figcaption>' + (notes.length ? '<ul class="diagram-notes">' + notes.map((note) => '<li>' + escapeHTML(note) + '</li>').join('') + '</ul>' : '') + '<details class="diagram-description"><summary>Text description of positions and groups</summary><ol>' + equivalent + '</ol>' + (asArray(diagram.groups).length ? '<p>Groups: ' + asArray(diagram.groups).map((group) => escapeHTML(group.label) + ' (positions ' + escapeHTML(Number(group.start) + 1) + '–' + escapeHTML(Number(group.end) + 1) + ')').join(' · ') + '</p>' : '') + '</details></figcaption></figure>';
  }

  function exportDiagram(path) {
    if (isAnalysisBusy()) return;
    const item = state.diagramExports.get(path);
    if (!item) return;
    const filename = stringValue(item.term).normalize('NFC').replace(/[^\p{L}\p{N}_-]/gu,'-').replace(/-+/g,'-').slice(0,80) || 'term';
    download('lexib-diagram-' + filename + '.svg','<?xml version="1.0" encoding="UTF-8"?>\n' + item.svg,'image/svg+xml;charset=utf-8');
    toast('SVG diagram is ready.');
  }

  function paginationLimit() {
    return Math.min(500,Math.max(1,Number(state.request && state.request.options && state.request.options.limit) || 100));
  }

  function findResultWord(path) {
    if (!/^w\d+(?:-[sc]\d+)*$/.test(path) || !state.result) return null;
    const root = path.match(/^w(\d+)/);
    let word = asArray(state.result.words)[Number(root[1])];
    for (const [,kind,index] of path.matchAll(/-([sc])(\d+)/g)) word = kind === 'c' ? asArray(word?.recovery?.completions)[Number(index)] : asArray(word?.segments)[Number(index)];
    return word || null;
  }

  function resetMatchDetails() {
    state.detailGeneration++;
    state.detailControllers.forEach((controller) => controller.abort());
    state.detailControllers.clear();
    state.matchDetails.clear();
  }

  function detailCache(word,path) {
    let cache = state.matchDetails.get(path);
    if (cache && cache.word === word) return cache;
    cache = {word,generation:state.detailGeneration,matches:new Map(),pending:new Map(),expected:new Map()};
    asArray(word.matches).forEach((match,index) => cache.matches.set((word.matchOffset || 0) + index,match));
    asArray(word.lemmaGroups).forEach((group) => asArray(group.forms).forEach((form) => formOffsets(form).forEach((offset) => cache.expected.set(offset,{group,form}))));
    state.matchDetails.set(path,cache);
    return cache;
  }

  function detailContextCurrent(cache,path) {
    return !state.closed && cache.generation === state.detailGeneration && findResultWord(path) === cache.word;
  }

  async function fetchDetailPage(word,path,offset) {
    const cache = detailCache(word,path), start = Math.floor(offset / 100) * 100;
    const count = Math.min(100,word.totalMatches - start);
    if (count < 1) throw new Error('The requested lexical record is unavailable.');
    if (Array.from({length:count},(_,index) => start + index).every((index) => cache.matches.has(index))) return cache;
    if (cache.pending.has(start)) return cache.pending.get(start);
    const request = {input:word.input || word.transliteration,options:{...state.request.options,missingSignMode:word.recovery ? state.request.options.missingSignMode || 'none' : 'none',offset:start,limit:count,clitics:false}};
    const controller = new AbortController();
    state.detailControllers.add(controller);
    const pending = (async () => {
      try {
        const response = await api('/api/analyze',{method:'POST',body:JSON.stringify(request),signal:controller.signal});
        if (!detailContextCurrent(cache,path)) throw new Error('The analysis has changed.');
        const next = asArray(response.words)[0];
        if (!next || next.matchOffset !== start || next.totalMatches !== word.totalMatches || next.partOfSpeech !== word.partOfSpeech || !Array.isArray(next.matches) || next.matches.length !== count || next.nextOffset !== start + count) throw new Error('Details do not match the current analysis. Run the check again.');
        next.matches.forEach((match,index) => {
          const expected = cache.expected.get(start + index);
          if (!expected || expected.form.form !== match.form || expected.group.lemma !== match.lemma || (expected.group.lemmaKey || '') !== (match.lemmaKey || '')) throw new Error('The lexical record does not match the expected lemma and form.');
        });
        next.matches.forEach((match,index) => {
          const expected = cache.expected.get(start + index);
          // A clitic segment is an exact-input request; keep its parent completion
          // provenance without running a second missing-sign search.
          if (!word.recovery && asArray(expected?.form.recoveryPaths).length && !asArray(match.recoveryPaths).length) {
            match = {...match,recoveryIds:expected.form.recoveryIds,recoveryPaths:expected.form.recoveryPaths.map((item) => ({...item,rules:match.rules || [],score:match.score}))};
          }
          cache.matches.set(start + index,match);
        });
        return cache;
      } finally {
        cache.pending.delete(start);
        state.detailControllers.delete(controller);
      }
    })();
    cache.pending.set(start,pending);
    return pending;
  }

  function findGroupedForm(word,offset) {
    for (const group of asArray(word.lemmaGroups)) {
      const form = asArray(group.forms).find((candidate) => formOffsets(candidate).includes(offset));
      if (form) return {group,form};
    }
    return null;
  }

  function refreshInlineDetails(path,form) {
    const details = $('lemma-explorer-' + path)?.querySelector('.lemma-form-detail[data-form-offset="' + form.firstMatchOffset + '"]');
    const content = details?.querySelector(':scope > .lemma-form-detail-content');
    if (content && details.open) content.innerHTML = renderInlineMatchDetails(form,path);
    updateActionState();
  }

  async function ensureFormDetails(path,offset) {
    const word = findResultWord(path), found = word && findGroupedForm(word,offset);
    if (!found || state.closed) return false;
    const {form} = found, key = form.firstMatchOffset, view = lemmaView(path), cache = detailCache(word,path);
    if (view.loadingForms.has(key)) return view.loadingForms.get(key);
    view.formErrors.delete(key);
    refreshInlineDetails(path,form);
    const promise = (async () => {
      try {
        for (const position of formOffsets(form)) {
          if (!cache.matches.has(position)) await fetchDetailPage(word,path,position);
          if (!detailContextCurrent(cache,path)) return false;
        }
        return true;
      } catch (error) {
        if (detailContextCurrent(cache,path)) view.formErrors.set(key,'Details could not be loaded. ' + (error.message || '') + ' You can try again.');
        return false;
      } finally {
        view.loadingForms.delete(key);
        if (detailContextCurrent(cache,path)) refreshInlineDetails(path,form);
      }
    })();
    view.loadingForms.set(key,promise);
    // Cached details can finish synchronously before the promise is stored.
    promise.finally(() => { if (view.loadingForms.get(key) === promise) view.loadingForms.delete(key); });
    return promise;
  }

  async function revealMatchedForm(path,offset) {
    if (isAnalysisBusy() || !state.ready) return false;
    const word = findResultWord(path), found = word && findGroupedForm(word,offset);
    if (!found) return false;
    state.revealing = {path,offset};
    updateActionState();
    $('results').setAttribute('aria-busy','true');
    showMessage('phonetic-error-' + path,'');
    showMessage('phonetic-navigation-' + path,'Opening the form within its lemma…');
    try {
      const {group,form} = found, view = lemmaView(path);
      if (!filteredLemmas(word,path).some((entry) => entry.group.id === group.id)) {
        view.query = '';
        $('lemma-filter-' + path).value = '';
      }
      const index = filteredLemmas(word,path).findIndex((entry) => entry.group.id === group.id);
      view.limit = Math.max(view.limit,Math.ceil((index + 1) / paginationLimit()) * paginationLimit());
      view.open.add(group.id); view.openForms.add(form.firstMatchOffset);
      refreshLemmaExplorer(path);
      if (!await ensureFormDetails(path,form.firstMatchOffset)) throw new Error(view.formErrors.get(form.firstMatchOffset) || 'Details could not be loaded.');
      const card = $('lemma-explorer-' + path)?.querySelector('.match-card[data-match-offset="' + offset + '"]');
      if (!card || state.closed) return false;
      document.querySelectorAll('.match-card.revealed-match').forEach((item) => item.classList.remove('revealed-match'));
      card.classList.add('revealed-match'); card.setAttribute('tabindex','-1'); card.focus({preventScroll:true});
      card.scrollIntoView({block:'center',behavior:window.matchMedia('(prefers-reduced-motion: reduce)').matches ? 'instant' : 'smooth'});
      toast('The form ' + form.form + ' appears in lemma ' + group.lemma + '.');
      return true;
    } catch (error) {
      if (!state.closed) showMessage('phonetic-error-' + path,error.message || 'Navigation failed. You can try again.');
      return false;
    } finally {
      state.revealing = null;
      if (!state.closed) { showMessage('phonetic-navigation-' + path,''); updateActionState(); $('results').setAttribute('aria-busy',String(isAnalysisBusy())); }
    }
  }

  function renderDoubtfulMatches(word,path) {
    const matches = asArray(word.doubtfulMatches);
    if (!matches.length) return '';
    const groups = new Map();
    matches.forEach((match,index) => {
      const key = match.lemmaKey || JSON.stringify([match.lemma,match.entryIds]);
      if (!groups.has(key)) groups.set(key,{lemma:match.lemma,lemmaKey:match.lemmaKey,entryIds:[],entryReferences:[],sources:[],items:[]});
      const group = groups.get(key);
      group.entryIds = [...new Set([...group.entryIds,...asArray(match.entryIds)])];
      group.entryReferences = [...new Map([...group.entryReferences,...asArray(match.entryReferences)].map(e=>[e.id,e])).values()];
      group.sources = [...new Set([...group.sources,...sourcesOf(match)])];
      group.items.push({match,index});
    });
    return '<details class="lemma-explorer morphology-review"><summary><strong>Doubtful Morpheus morphological associations · ' + formatNumber(matches.length) + ' records / ' + formatNumber(groups.size) + ' lemmas</strong></summary><p>These pass the spelling check, but the form–lemma link requires verification. They are excluded from primary results. Absence of the exact form in LSJ does not prove that the form is wrong.</p>' + [...groups.values()].map(group=>'<details class="lemma-group"><summary><strong>' + escapeHTML(group.lemma) + '</strong> <small>' + escapeHTML(group.lemmaKey || '') + '</small> ' + entryButtons(group,{onlySource:'LSJ',inline:true}) + ' · ' + formatNumber(group.items.length) + ' forms</summary><div class="lemma-group-body">' + group.items.map(({match,index})=>renderMatch(match,index,true,{excludeSource:'LSJ',wordPath:path,provenanceKind:'doubtful'})).join('') + '</div></details>').join('') + '</details>';
  }

  function renderWord(word, index, nested = false, path = 'w' + index) {
    const tokens = asArray(word.tokens || word.signs);
    const phonetics = asArray(word.phonetics || word.reconstructions).filter((option) => option && (option.kind === 'documented' || option.kind === 'literal'));
    const matches = asArray(word.matches);
    const total = word.totalMatches == null ? matches.length : word.totalMatches;
    const checkStatus = word.statistics && word.statistics.status;
    const blocked = checkStatus === 'blocked' || checkStatus === 'empty';
    const transliteration = word.transliteration || word.transcription || word.input || '';
    const tokensHTML = tokens.length ? '<div class="sign-sequence">' + tokens.map(renderToken).join('<span class="token-join" aria-hidden="true">–</span>') + '</div>' : '<div class="no-match">No syllabogram sequence was recognized.</div>';

    const segments = nested ? [] : asArray(word.segments);
    const segmentHTML = segments.length ? '<details class="segmentation"><summary>Possible clitic segmentation — rule 9</summary><p>The full written word is retained above. The following segmentation is a hypothesis. Segment counts are shown separately and are not added to original-term totals.</p><div class="segmentation-parts">' + segments.map((segment, partIndex) => renderWord(segment, partIndex, true,path + '-s' + partIndex)).join('') + '</div></details>' : '';
    const countLabel = blocked ? statisticsStatus[checkStatus] : formatNumber(total) + (total === 1 ? ' lexical match' : ' lexical matches') + (checkStatus === 'partial' ? ' · partial check' : checkStatus === 'cancelled' ? ' · cancelled' : '');
    return '<article id="word-' + escapeHTML(path) + '" data-word-path="' + escapeHTML(path) + '" class="word-card' + (nested ? ' nested-word' : '') + '"><header class="word-header"><div class="word-heading"><span class="word-number">' + (nested ? 'SEGMENT ' : 'WORD ') + String(index + 1).padStart(2, '0') + '</span><h3>' + escapeHTML(transliteration) + '</h3>' +
      (word.input && word.input !== transliteration ? '<span class="word-input">of ' + escapeHTML(word.input) + '</span>' : '') + (word.recovery ? '<span class="word-input">Surviving input · restoration checked separately</span>' : '') + '</div><span class="word-count">' + escapeHTML(countLabel) + '</span></header>' + (word.recovery ? renderRecoveryOverview(word,path) : renderStatistics(word.statistics)) +
      '<section class="step-block"><h4 class="step-label"><span>1</span> Recognition &amp; transliteration <span class="muted">Written signs</span></h4>' + tokensHTML + (asArray(word.warnings).length ? '<div class="word-notices">' + warningHTML(word.warnings) + '</div>' : '') + '</section>' +
      '<section class="step-block"><h4 class="step-label"><span>2</span> Phonetic possibilities <span class="muted">Rule-based</span></h4>' + renderDiagram(word.diagram,transliteration,path) + (word.recovery ? renderRecoveryExplorer(word,path) : '') +
        renderMatchedPhonetics(word,path) + (phonetics.length ? '<div class="illustrative-phonetics"><h5>Examples and simple readings</h5><div class="phonetic-list">' + phonetics.map(renderPhonetic).join('') + '</div><p class="section-caption">Reconstructions and simple readings are considered separately from lexical matches and are not counted among compatible forms.</p></div>' : '') + '</section>' +
      '<section class="step-block lemma-results-step"><h4 class="step-label"><span>3</span> Greek results by lemma <span class="muted">LSJ · Morpheus · Hesychius</span></h4>' + renderLemmaExplorer(word,path) + renderDoubtfulMatches(word,path) + '</section>' + segmentHTML + '</article>';
  }

  function renderResults(data) {
    const words = asArray(data.words);
    const scope = analysisScope();
    $('analysis-scope').textContent = 'Active lexical comparison filter: ' + scope.label + '.';
    $('analysis-scope').dataset.partOfSpeech = scope.partOfSpeech;
    $('analysis-scope').hidden = false;
    state.diagramExports.clear();
    resetMatchDetails();
    state.phoneticViews.clear();
    state.lemmaViews.clear();
    state.recoveryViews.clear();
    $('analysis-warnings').innerHTML = warningHTML(data.warnings) + (words.length ? '<p class="section-caption compatibility-note">Matches check spelling compatibility; they do not prove identity or meaning.</p>' : '');
    $('results').innerHTML = renderStatistics(data.statistics,true) + (words.length ? words.map((word, index) => renderWord(word, index)).join('') : '<div class="empty-state small-empty"><h3>No words to analyze were found.</h3><p>Enter Linear B signs, numbers such as *37 or transliteration such as ti-ri-po.</p></div>');
    const time = Number(data.elapsedMs);
    $('result-summary').textContent = words.length + (words.length === 1 ? ' word' : ' words') + (Number.isFinite(time) ? ' · ' + (time < 1000 ? Math.round(time) + ' ms' : (time / 1000).toLocaleString('en-US', {maximumFractionDigits:2}) + ' s') : '');
    updateActionState();
  }

  async function analyze(event) {
    if (event) event.preventDefault();
    if (isAnalysisBusy() || !state.ready) return;
    const input = $('text-input').value.trim();
    if (!input) { showMessage('analysis-error', 'Enter a word or sign sequence to analyze.'); $('text-input').focus(); return; }
    showMessage('analysis-error', '');
    showMessage('analysis-status', '');
    showMessage('export-status', '');
    const request = {input, options:{limit:Number($('limit-input').value), experimental:$('experimental-input').checked, clitics:$('clitics-input').checked, partOfSpeech:$('pos-input').value,missingSignMode:$('missing-sign-input').value}};
    const controller = new AbortController();
    state.analysisController = controller; state.pendingRequest = request; state.cancelRequested = false;
    resetMatchDetails();
    setBusy(true);
    $('analysis-scope').hidden = true;
    $('analysis-warnings').innerHTML = '';
    $('results').innerHTML = '<div class="processing"><span class="spinner" aria-hidden="true"></span><span>' + (effectiveMissingSignMode(request) !== 'none' ? 'Testing one missing written sign and checking each complete spelling… Restoration examines many spellings and may take longer. You can cancel the check.' : 'Applying spelling rules and comparing the embedded dictionaries…') + '</span></div>';
    try {
      const data = await api('/api/analyze', {method:'POST', body:JSON.stringify(request),signal:controller.signal});
      if (state.closed || controller.signal.aborted) return;
      if (data.error) throw new Error(textOf(data.error));
      state.result = data; state.request = request;
      renderResults(data);
      if (data.cancelled) showMessage('analysis-status','The check stopped before completion. Coverage and unchecked spellings are identified in the results.');
    } catch (error) {
      if (state.closed) return;
      const cancelled = error.name === 'AbortError' || controller.signal.aborted;
      if (cancelled) showMessage('analysis-status','The check was cancelled.' + (state.result ? ' The previous analysis is displayed again with its own options.' : ' You can change input or options and try again.'));
      else showMessage('analysis-error', error.message || 'Analysis failed.');
      if (state.result) renderResults(state.result);
      else $('results').innerHTML = '<div class="empty-state small-empty"><h3>' + (cancelled ? 'The check was cancelled.' : 'Analysis failed.') + '</h3><p>Check the input and try again.</p></div>';
    } finally { state.analysisController = null; state.pendingRequest = null; state.cancelRequested = false; if (!state.closed) setBusy(false); }
  }

  function cancelAnalysis() {
    if (!state.busy && !state.exporting) return;
    state.cancelRequested = true;
    state.analysisController?.abort();
    state.detailControllers.forEach((controller) => controller.abort());
    updateActionState();
  }

  function renderSigns() {
    const query = $('sign-search').value.trim().toLowerCase().replace(/\*/g, '');
    const signs = state.signs.filter((sign) => !query || [sign.label, sign.id, asArray(sign.values).join(' '), asArray(sign.aliases).join(' ')].join(' ').toLowerCase().includes(query));
    $('syllabary-content').innerHTML = signs.length ? signs.map((sign) => '<button type="button" class="sign-card ' + escapeHTML(sign.category || 'basic') + '" data-insert-sign="' + escapeHTML(sign.category === 'unknown' ? signId(sign) : signLabel(sign)) + '" title="' + escapeHTML(sign.note || 'Insert into text') + '"><span class="sign-glyph">' + escapeHTML(sign.glyph || '·') + '</span><span class="sign-name">' + escapeHTML(signLabel(sign)) + '<span class="sign-id">' + escapeHTML(signId(sign)) + '</span></span><span class="sign-values">' + escapeHTML(asArray(sign.values).join(' · ') || (sign.category === 'unknown' ? 'Unestablished value' : '')) + '</span>' + (sign.category === 'unknown' ? '<span class="sign-status">HYPOTHETICAL / UNTRANSCRIBED</span>' : '') + '</button>').join('') : '<p class="muted">No sign matches the search.</p>';
  }

  function updateSelection() {
    const input = $('text-input').value.trim();
    $('syllabary-selected').hidden = !input;
    $('selected-transcription').textContent = input.length > 100 ? input.slice(0, 100) + '…' : input;
  }

  function insertSign(label) {
    const input = $('text-input');
    const start = input.selectionStart == null ? input.value.length : input.selectionStart;
    const end = input.selectionEnd == null ? input.value.length : input.selectionEnd;
    const before = input.value.slice(0, start);
    const after = input.value.slice(end);
    const left = before && !/[\s,;\-‐–—]$/.test(before) ? '-' : '';
    const right = after && !/^[\s,;\-‐–—]/.test(after) ? '-' : '';
    const inserted = left + label + right;
    input.value = before + inserted + after;
    const next = start + inserted.length;
    input.setSelectionRange(next, next);
    updateSelection();
    toast('Sign added ' + label + '.');
  }

  async function searchDictionary(event) {
    if (event) event.preventDefault();
    if (state.searching || !state.ready) return;
    const query = $('dictionary-input').value.trim();
    if (!query) { $('dictionary-input').focus(); return; }
    state.searching = true; $('dictionary-button').disabled = true;
    showMessage('dictionary-error', '');
    $('dictionary-results').setAttribute('aria-busy', 'true');
    $('dictionary-results').innerHTML = '<div class="processing"><span class="spinner" aria-hidden="true"></span>Searching dictionaries…</div>';
    try {
      const data = await api('/api/search?q=' + encodeURIComponent(query) + '&limit=100');
      const results = Array.isArray(data) ? data : asArray(data.results || data.matches);
      const total = data.total == null ? results.length : data.total;
      $('dictionary-results').innerHTML = results.length ? '<p class="dictionary-summary">' + formatNumber(total) + ' results for “' + escapeHTML(query) + '”' + (total > results.length ? ' · showing the first ' + results.length : '') + '</p><div class="match-list">' + results.map(renderMatch).join('') + '</div>' : '<div class="empty-state small-empty"><h3>No form found for “' + escapeHTML(query) + '”.</h3><p>Try a different lemma or part of the word.</p></div>';
    } catch (error) {
      showMessage('dictionary-error', error.message || 'Search failed.');
      $('dictionary-results').innerHTML = '';
    } finally { state.searching = false; updateActionState(); $('dictionary-results').setAttribute('aria-busy', 'false'); }
  }

  async function openEntry(id) {
    const request = ++state.entryRequest;
    $('entry-title').textContent = 'Lemma';
    $('entry-source').textContent = 'DICTIONARY ENTRY';
    $('entry-attribution').hidden = true;
    $('entry-reference').textContent = '';
    $('entry-reference').hidden = true;
    $('entry-source-link').hidden = true;
    $('entry-source-link').removeAttribute('href');
    $('entry-content').textContent = 'Loading entry…';
    if (!$('entry-dialog').open) $('entry-dialog').showModal();
    try {
      const entry = await api('/api/entry?id=' + encodeURIComponent(id));
      if (request !== state.entryRequest) return;
      if (entry.error) throw new Error(textOf(entry.error));
      const source = sourceLabel(entry.source || 'LSJ');
      $('entry-source').textContent = source + ' · DICTIONARY ENTRY';
      $('entry-title').textContent = entry.headword || entry.lemma || entry.form || 'Lemma';
      $('entry-content').textContent = entry.text || entry.definition || 'No text available for this entry.';
      $('entry-content').scrollTop = 0;
      $('entry-reference').textContent = (entry.reference || '').replace('ψηφιακή μεταγραφή','digital transcription').replace('εγγραφή','entry');
      $('entry-reference').hidden = !entry.reference;
      const url = sourceURL(entry.url);
      $('entry-attribution').hidden = !entry.reference && !url;
      if (url) {
        $('entry-source-link').href = url;
        $('entry-source-link').textContent = source === 'Hesychius' ? 'Wikisource source' : 'View source';
        $('entry-source-link').hidden = false;
      }
    } catch (error) { if (request === state.entryRequest) $('entry-content').textContent = error.message || 'Entry unavailable.'; }
  }

  function renderRules() {
    $('rules-list').innerHTML = rules.map((rule) => '<details class="rule-card" id="rule-' + rule.id + '"><summary><span>' + rule.id.padStart(2, '0') + '</span>' + escapeHTML(rule.title) + '</summary><div class="rule-card-content"><p>' + escapeHTML(rule.text) + '</p><p class="rule-example">' + escapeHTML(rule.example) + '</p><p class="rule-reference">' + escapeHTML(rule.reference) + '</p></div></details>').join('');
  }

  function revealRule(number) {
    const match = stringValue(number).match(/[1-9]/);
    activateTab('rules');
    const target = match ? $('rule-' + match[0]) : null;
    if (target) { target.open = true; target.scrollIntoView({block:'center', behavior:'smooth'}); target.querySelector('summary').focus({preventScroll:true}); }
  }

  function renderMeta(meta) {
    state.meta = meta;
    $('lsj-count').textContent = formatNumber(meta.lsjEntries);
    $('morpheus-count').textContent = formatNumber(meta.morpheusUniqueForms == null ? meta.morpheusForms : meta.morpheusUniqueForms);
    $('morpheus-detail').textContent = meta.morpheusUniqueAnalyses ? formatNumber(meta.morpheusUniqueAnalyses) + ' distinct analyses' : '';
    $('hesychius-count').textContent = formatNumber(meta.hesychiusAvailableEntries == null ? meta.hesychiusEntries : meta.hesychiusAvailableEntries);
    $('hesychius-detail').textContent = [meta.hesychiusEntries == null ? '' : formatNumber(meta.hesychiusEntries) + ' in the original source',meta.hesychiusExcludedByLSJEntries == null ? '' : formatNumber(meta.hesychiusExcludedByLSJEntries) + ' excluded because present in LSJ',meta.hesychiusAvailableForms == null ? '' : formatNumber(meta.hesychiusAvailableForms) + ' available forms',meta.hesychiusIndexedForms == null ? '' : formatNumber(meta.hesychiusIndexedForms) + ' in the phonetic check',meta.hesychiusLookupOnlyForms ? formatNumber(meta.hesychiusLookupOnlyForms) + ' in dictionary search only' : ''].filter(Boolean).join(' · ');
    $('hesychius-edition').textContent = 'Wikisource transcription with recorded revisions; specific print edition not established.';
    $('app-version').textContent = meta.appVersion || meta.version ? '· ' + (meta.appVersion || meta.version) : '';
    $('data-version').textContent = meta.dataVersion || meta.buildDate || '';
    const sources = asArray(meta.sources);
    $('data-sources').innerHTML = sources.length ? sources.map((source) => {
      const name = source.name || source.title || 'Data source';
      const url = sourceURL(source.url);
      return '<div class="source-item">' + (url ? '<a href="' + escapeHTML(url) + '" target="_blank" rel="noopener noreferrer">' + escapeHTML(name) + ' →</a>' : '<strong>' + escapeHTML(name) + '</strong>') + (source.license ? '<small>License: ' + escapeHTML(source.license) + '</small>' : '') + (source.note ? '<small>' + escapeHTML(source.note) + '</small>' : '') + '</div>';
    }).join('') : '<p class="muted">Licenses and detailed provenance are included with the application.</p>';
    if (asArray(meta.notes).length) $('data-sources').insertAdjacentHTML('beforeend', asArray(meta.notes).map((note) => '<p class="muted small">' + escapeHTML(textOf(note)) + '</p>').join(''));
  }

  function download(name, content, type) {
    const blob = new Blob([content], {type});
    const url = URL.createObjectURL(blob);
    const anchor = document.createElement('a');
    anchor.href = url; anchor.download = name; document.body.appendChild(anchor); anchor.click(); anchor.remove();
    setTimeout(() => URL.revokeObjectURL(url), 10000);
  }

  async function completeExportResult() {
    const source = state.result;
    function cachedWordComplete(word,path) {
      const cache = detailCache(word,path);
      for (let offset = 0; offset < word.totalMatches; offset++) if (!cache.matches.has(offset)) return false;
      return asArray(word.segments).every((segment,index) => cachedWordComplete(segment,path + '-s' + index)) && asArray(word.recovery?.completions).every((completion,index) => asArray(completion.segments).every((segment,partIndex) => cachedWordComplete(segment,path + '-c' + index + '-s' + partIndex)));
    }
    // A broad recovery can exceed the server's bounded page cache. Obtain its
    // complete result once instead of repeating recovery for every export page.
    if (asArray(source.words).some((word) => word.recovery) && !asArray(source.words).every((word,index) => cachedWordComplete(word,'w' + index))) {
      const controller = new AbortController(), generation = state.detailGeneration;
      state.detailControllers.add(controller);
      try {
        const full = await api('/api/analyze?full=1',{method:'POST',body:JSON.stringify(state.request),signal:controller.signal});
        if (state.cancelRequested || controller.signal.aborted) throw new DOMException('Export cancelled.','AbortError');
        if (state.closed || source !== state.result || generation !== state.detailGeneration) throw new Error('The analysis has changed. Run the export again.');
        const pending = [];
        function validateFullWord(word,complete,path) {
          if (!complete || complete.input !== word.input || complete.transliteration !== word.transliteration || complete.partOfSpeech !== word.partOfSpeech || complete.totalMatches !== word.totalMatches || complete.totalLemmas !== word.totalLemmas || !Array.isArray(complete.matches) || complete.matches.length !== word.totalMatches || complete.matchOffset !== 0 || complete.nextOffset !== word.totalMatches || complete.hasMore) throw new Error('The complete export does not match the cached analysis. Run the check again.');
          const cache = detailCache(word,path);
          complete.matches.forEach((match,index) => {
            const expected = cache.expected.get(index);
            if (!expected || expected.form.form !== match.form || expected.group.lemma !== match.lemma || (expected.group.lemmaKey || '') !== (match.lemmaKey || '')) throw new Error('The complete lexical record does not match the expected lemma and form.');
          });
          const segments = asArray(word.segments), completeSegments = asArray(complete.segments);
          if (segments.length !== completeSegments.length || Boolean(word.recovery) !== Boolean(complete.recovery)) throw new Error('The complete export contains different restoration or clitic segmentation hypotheses.');
          segments.forEach((segment,index) => validateFullWord(segment,completeSegments[index],path + '-s' + index));
          const completions = asArray(word.recovery?.completions), fullCompletions = asArray(complete.recovery?.completions);
          if (completions.length !== fullCompletions.length || word.recovery?.status !== complete.recovery?.status) throw new Error('Restoration coverage has changed. Run the check again.');
          completions.forEach((completion,index) => {
            const other = fullCompletions[index];
            if (completion.id !== other.id || completion.transliteration !== other.transliteration || completion.status !== other.status || completion.totalMatches !== other.totalMatches || asArray(completion.segments).length !== asArray(other.segments).length) throw new Error('Complete restored spellings do not match the cached analysis.');
            asArray(completion.segments).forEach((segment,partIndex) => validateFullWord(segment,other.segments[partIndex],path + '-c' + index + '-s' + partIndex));
          });
          pending.push({cache,matches:complete.matches});
        }
        if (full.cancelled || asArray(full.words).length !== asArray(source.words).length) throw new Error('Not all terms for the complete export were collected.');
        asArray(source.words).forEach((word,index) => validateFullWord(word,full.words[index],'w' + index));
        pending.forEach(({cache,matches}) => matches.forEach((match,index) => cache.matches.set(index,match)));
      } finally { state.detailControllers.delete(controller); }
    }
    const result = structuredClone(source);
    async function completeWord(word,output,path) {
      if (state.cancelRequested) throw new DOMException('Export cancelled.','AbortError');
      const cache = detailCache(word,path);
      for (let offset = 0; offset < word.totalMatches; offset += 100) {
        if (state.cancelRequested) throw new DOMException('Export cancelled.','AbortError');
        await fetchDetailPage(word,path,offset);
        if (!detailContextCurrent(cache,path)) throw new Error('The analysis has changed. Run the export again.');
      }
      output.matches = Array.from({length:word.totalMatches},(_,offset) => cache.matches.get(offset));
      if (output.matches.some((match) => !match)) throw new Error('Not all lexical records were collected.');
      output.matchOffset = 0; output.nextOffset = output.matches.length; output.hasMore = false; output.truncated = false;
      if (output.statistics) output.statistics.displayedEntries = output.matches.length;
      output.lemmaGroups = referenceOnlyGroups(output.lemmaGroups);
      for (let index = 0; index < asArray(word.segments).length; index++) await completeWord(word.segments[index],output.segments[index],path + '-s' + index);
      for (let index = 0; index < asArray(word.recovery?.completions).length; index++) {
        const completion = word.recovery.completions[index], completed = output.recovery.completions[index];
        for (let partIndex = 0; partIndex < asArray(completion.segments).length; partIndex++) await completeWord(completion.segments[partIndex],completed.segments[partIndex],path + '-c' + index + '-s' + partIndex);
      }
    }
    for (let index = 0; index < asArray(source.words).length; index++) await completeWord(source.words[index],result.words[index],'w' + index);
    return result;
  }

  async function withCompleteExport(create) {
    if (!state.result || isAnalysisBusy()) return;
    const scope = analysisScope(), request = structuredClone(state.request);
    state.cancelRequested = false; state.exporting = true; updateActionState(); $('results').setAttribute('aria-busy','true');
    const status = $('export-status'); status.classList.remove('error');
    showMessage('export-status','Preparing all compatible records for export…');
    try {
      const result = await completeExportResult();
      if (state.closed) return;
      create(result,scope,request);
      showMessage('export-status','The complete export is ready. It includes all available compatible forms, separate doubtful records, all restorations and exact rule paths, regardless of expanded groups. Recorded coverage status is retained.');
    } catch (error) {
      if (!state.closed) {
        if (error.name === 'AbortError' || state.cancelRequested) showMessage('export-status','Export cancelled. No partial file was created.');
        else { status.classList.add('error'); showMessage('export-status','Export failed. ' + (error.message || '') + ' No partial file was created. Click export to try again.'); }
      }
    } finally {
      state.exporting = false; state.cancelRequested = false;
      if (!state.closed) { updateActionState(); $('results').setAttribute('aria-busy',String(isAnalysisBusy())); }
    }
  }

  function exportJSON() {
    return withCompleteExport((result,scope,request) => {
      const payload = {application:'LexiB',version:state.meta && (state.meta.appVersion || state.meta.version),exportedAt:new Date().toISOString(),exportScope:'all_compatible_matches',morphologyReviewScope:'doubtfulMatches_are_separate_from_primary_matches',analysisScope:scope,request,result,dictionaryMetadata:state.meta};
      download('lexib-results-' + new Date().toISOString().slice(0,10) + '.json',JSON.stringify(payload,null,2),'application/json;charset=utf-8');
      toast('Complete JSON export is ready.');
    });
  }

  function csvCell(value) {
    let text = stringValue(value);
    if (/^[\s\u0000-\u001f]*[=+@-]/.test(text)) text = "'" + text;
    return '"' + text.replace(/"/g, '""') + '"';
  }

  function fullCSVRows(result,scope) {
    const scopeCells = [scope.partOfSpeech,scope.label];
    const metricColumns = ['Metric scope','Check status','Phonetic forms of candidate dictionary words','Greek words checked','Lexical records checked','Compatible phonetic forms','Compatible Greek words','Compatible records before display limit','Records displayed','Search keys','Original terms','Completed terms','Partially checked terms','Unchecked terms','First result offset (0-based)','Next loading offset','More results available','Candidate records before part-of-speech filtering','Records excluded by filter','Candidate records without a part-of-speech classification','Cancelled terms','Separate doubtful Morpheus records'];
    const rows = [['Input','Transliteration','Result type','Greek form','Lemma','Phonetic form','Sources','Morphology','Rules','Rule cost','Dictionary entries','Notes','Source lemma key',...metricColumns,'Part-of-speech filter code','Parts of speech of analysis',...recoveryCSVColumns]];
    const appendResultRow = (row,recoveryCells = recoveryCSVCells()) => rows.push([...row,...new Array(metricColumns.length).fill(''),...scopeCells,...recoveryCells]);
    function appendStatistics(stats,metricScope,word,context = '') {
      if (!stats) return;
      const aggregate = metricScope === 'Original term totals';
      const status = aggregate ? aggregateStatus(stats) : stats.status;
      const note = aggregate ? 'Totals per original term; the same word may be counted in multiple terms. Clitic segmentations are excluded.' : word?.recovery ? 'Lexical work is summed per complete spelling. Compatible records/words for the original term are the merged set; separate work and restoration counts are recorded in the restoration data.' : 'Phonetic forms concern candidate dictionary words, not every theoretical combination.';
      const statusNote = ['blocked','empty'].includes(status) ? 'No lexical check was performed; zeros do not mean a completed search with no results.' : ['partial','cancelled'].includes(status) ? 'Counts describe an incomplete check.' : '';
      const row = new Array(13).fill('');
      row[0] = word?.input || ''; row[1] = word?.transliteration || ''; row[2] = 'Check statistics'; row[11] = [context,note,statusNote].filter(Boolean).join(' | ');
      rows.push([...row,metricScope,status,stats.computedForms,stats.checkedWords,stats.checkedEntries,stats.matchedForms,stats.matchedWords,stats.matchedEntries,stats.displayedEntries,stats.searchKeys,stats.terms,stats.completedTerms,stats.partialTerms,stats.blockedTerms,word?.matchOffset,word?.nextOffset,word?.hasMore,stats.candidateEntries,stats.excludedEntries,stats.unclassifiedEntries,stats.cancelledTerms,stats.doubtfulEntries,...scopeCells,...recoveryCSVCells()]);
    }
    function appendRecovery(word) {
      const recovery = word.recovery;
      if (!recovery) return;
      const overview = new Array(13).fill('');
      overview[0] = word.input; overview[1] = word.transliteration; overview[2] = 'Restoration coverage and metrics';
      appendResultRow(overview,recoveryCSVCells(recovery));
      for (const completion of asArray(recovery.completions)) {
        const row = new Array(13).fill('');
        row[0] = word.input; row[1] = word.transliteration; row[2] = 'Complete restored spelling';
        row[11] = asArray(completion.warnings).map(textOf).join(' | ');
        appendResultRow(row,recoveryCSVCells(null,null,completion));
      }
    }
    appendStatistics(result.statistics,'Original term totals',null);
    function appendWord(word,context = '') {
      const matches = asArray(word.matches);
      const notes = [context,...asArray(word.warnings).map(textOf)].filter(Boolean).join(' | ');
      appendStatistics(word.statistics,context ? 'Hypothetical clitic segment (separate from totals)' : 'Original term',word,context);
      appendRecovery(word);
      if (matches.length) for (const match of matches) {
        const hesychiusGloss = sourcesOf(match).some((source) => /^hesychius$/i.test(source)) && match.gloss ? 'Hesychius gloss: ' + stringValue(match.gloss) : '';
        const paths = asArray(match.recoveryPaths);
        for (const item of paths.length ? paths : [null]) {
          const pathRules = asArray(item ? item.rules : match.rules), score = item ? item.score : match.score;
          appendResultRow([word.input,word.transliteration,(context ? 'Hypothetical clitic segmentation · ' : '') + (item ? 'Lexical match under restoration' : 'Lexical match'),match.form,match.lemma,phoneticText(match.phonetic),sourcesOf(match).map(sourceLabel).join(' / '),analysisText(match),pathRules.map((rule) => ruleNumber(rule) + (rule && typeof rule === 'object' ? ': ' + (rule.detail || rule.title || '') : '')).join(' | '),score,asArray(match.entryIds).join(' / '),[notes,hesychiusGloss,match.morphologyEvidence].filter(Boolean).join(' | '),match.lemmaKey],recoveryCSVCells(null,item));
        }
      } else if (asArray(word.phonetics).length) asArray(word.phonetics).forEach((option) => appendResultRow([word.input,word.transliteration,(context ? 'Hypothetical clitic segmentation · ' : '') + 'Phonetic alternative — no lexical match',option.greek,'',phoneticText(option.phonetic),'','',asArray(option.rules).map(ruleNumber).join(' / '),'','',[option.note,notes].filter(Boolean).join(' | '),'']));
      else appendResultRow([word.input,word.transliteration,(context ? 'Hypothetical clitic segmentation · ' : '') + (['blocked','empty'].includes(word.statistics?.status) ? 'No lexical check performed' : ['partial','cancelled'].includes(word.statistics?.status) ? 'Check incomplete' : 'No result'),'','','','','','','','',notes,'']);
      for (const match of asArray(word.doubtfulMatches)) {
        const paths = asArray(match.recoveryPaths);
        for (const item of paths.length ? paths : [null]) {
          const rules = asArray(item ? item.rules : match.rules);
          appendResultRow([word.input,word.transliteration,'Doubtful Morpheus morphological association',match.form,match.lemma,phoneticText(match.phonetic),sourcesOf(match).map(sourceLabel).join(' / '),analysisText(match),rules.map((r)=>ruleNumber(r)+': '+(r.detail || r.title || '')).join(' | '),item ? item.score : match.score,asArray(match.entryIds).join(' / '),[context,match.morphologyReview].filter(Boolean).join(' | '),match.lemmaKey],recoveryCSVCells(null,item));
        }
      }
      asArray(word.segments).forEach((segment) => appendWord(segment,'Possible segment of written word ' + (word.transliteration || word.input) + '· rule 9.'));
      asArray(word.recovery?.completions).forEach((completion) => asArray(completion.segments).forEach((segment) => appendWord(segment,'Possible clitic segment of restoration ' + completion.transliteration + ' (' + completion.id + ') of input ' + word.input + '· rule 9.')));
    }
    asArray(result.words).forEach((word) => appendWord(word));
    return rows;
  }

  function exportCSV() {
    return withCompleteExport((result,scope) => {
      download('lexib-results-' + new Date().toISOString().slice(0,10) + '.csv','\ufeff' + fullCSVRows(result,scope).map((row) => row.map(csvCell).join(';')).join('\r\n'),'text/csv;charset=utf-8');
      toast('Complete CSV export is ready.');
    });
  }

  async function importText(file) {
    if (!file) return;
    if (file.size > 1024 * 1024) { showMessage('analysis-error', 'Select a plain text file up to 1 MB.'); return; }
    try { $('text-input').value = await file.text(); updateSelection(); updateMissingSignHelp(); toast('Text imported. Select “Analyze text”.'); }
    catch { showMessage('analysis-error', 'File could not be read. Use a UTF-8 .txt file.'); }
  }

  async function quit() {
    if (state.closed) return;
    try { await api('/api/quit', {method:'POST', body:'{}'}); }
    catch { /* The local process may close before the final response arrives. */ }
    state.closed = true;
    state.analysisController?.abort();
    resetMatchDetails();
    clearTimeout(state.bootTimer);
    document.body.innerHTML = '<main class="closed-state"><span class="brand-mark" aria-hidden="true">𐀴</span><h1>LexiB is closed.</h1><p>You can close this window.<br>To start a new session, reopen the application executable.</p></main>';
    document.title = 'LexiB · Application closed';
  }

  document.querySelector('.tabbar').addEventListener('keydown', (event) => {
    if (!['ArrowLeft','ArrowRight','Home','End'].includes(event.key)) return;
    const tabs = [...document.querySelectorAll('[data-tab]')];
    const index = tabs.findIndex((tab) => tab.dataset.tab === state.activeTab);
    const next = event.key === 'Home' ? 0 : event.key === 'End' ? tabs.length - 1 : (index + (event.key === 'ArrowRight' ? 1 : -1) + tabs.length) % tabs.length;
    event.preventDefault(); activateTab(tabs[next].dataset.tab, true);
  });

  document.addEventListener('click', (event) => {
    const button = event.target.closest('button, a.brand');
    if (!button) return;
    if (button.dataset.tab) activateTab(button.dataset.tab);
    if (button.dataset.go) { activateTab(button.dataset.go); $('text-input').focus(); }
    if (button.classList.contains('brand')) { event.preventDefault(); activateTab('analyzer'); }
    if (button.dataset.example) { $('text-input').value = button.dataset.example; $('missing-sign-input').value = button.dataset.missingSignMode || 'none'; $('text-input').focus(); showMessage('analysis-error', ''); updateSelection(); updateMissingSignHelp(); if (!isAnalysisBusy() && state.ready) analyze(); }
    if (button.dataset.insertSign) insertSign(button.dataset.insertSign);
    if (button.dataset.entry) { event.preventDefault(); event.stopPropagation(); openEntry(button.dataset.entry); }
    if (button.dataset.rule) revealRule(button.dataset.rule);
    if (button.dataset.exportDiagram) exportDiagram(button.dataset.exportDiagram);
    if (button.dataset.inspectCompletion) selectCompletion(button.dataset.inspectCompletion,button.dataset.recoveryId,0,true);
    if (button.dataset.recoveryReset) selectCompletion(button.dataset.recoveryReset,'');
    if (button.hasAttribute('data-provenance-more')) { const details = button.closest('.recovery-provenance'); if (details) hydrateRecoveryProvenance(details,true); }
    if (button.dataset.phoneticMore) { phoneticView(button.dataset.phoneticMore).limit += 12; refreshPhoneticExplorer(button.dataset.phoneticMore); }
    if (button.dataset.phoneticReset) {
      const path = button.dataset.phoneticReset;
      const input = $('phonetic-filter-' + path);
      input.value = ''; filterPhonetics(path,''); input.focus();
    }
    if (button.dataset.revealMatch) revealMatchedForm(button.dataset.revealMatch,Number(button.dataset.matchOffset));
    if (button.dataset.lemmaDetailsRetry) ensureFormDetails(button.dataset.lemmaDetailsRetry,Number(button.dataset.formOffset));
    if (button.dataset.lemmaMore) { lemmaView(button.dataset.lemmaMore).limit += paginationLimit(); refreshLemmaExplorer(button.dataset.lemmaMore); }
    if (button.dataset.lemmaReset) {
      const path = button.dataset.lemmaReset;
      const input = $('lemma-filter-' + path);
      input.value = ''; filterLemmas(path,''); input.focus();
    }
    if (button.dataset.exportLemmas) exportLemmas(button.dataset.exportLemmas,button.dataset.format);
  });
  document.addEventListener('toggle', (event) => {
    const details = event.target;
    if (!details.isConnected) return;
    if (details.matches?.('.recovery-provenance')) { if (details.open) hydrateRecoveryProvenance(details); return; }
    if (details.matches?.('.lemma-form-detail')) {
      const path = details.dataset.formPath, offset = Number(details.dataset.formOffset);
      const word = findResultWord(path), found = word && findGroupedForm(word,offset);
      if (!found) return;
      const view = lemmaView(path);
      if (details.open) { view.openForms.add(found.form.firstMatchOffset); ensureFormDetails(path,offset); }
      else view.openForms.delete(found.form.firstMatchOffset);
      return;
    }
    if (!details.matches?.('.lemma-group')) return;
    const path = details.dataset.lemmaPath;
    const group = asArray(findResultWord(path)?.lemmaGroups)[Number(details.dataset.lemmaIndex)];
    if (!group || group.id !== details.dataset.lemmaId) return;
    const view = lemmaView(path);
    if (details.open) {
      view.open.add(group.id);
      const body = details.querySelector(':scope > .lemma-group-body');
      if (body && !body.childElementCount) { body.innerHTML = renderLemmaBody(group,path); updateActionState(); }
    } else view.open.delete(group.id);
  },true);
  document.addEventListener('input', (event) => {
    if (event.target.dataset.phoneticFilter) filterPhonetics(event.target.dataset.phoneticFilter,event.target.value);
    if (event.target.dataset.lemmaFilter) filterLemmas(event.target.dataset.lemmaFilter,event.target.value);
  });
  document.addEventListener('change', (event) => {
    if (event.target.dataset.recoverySelect) selectCompletion(event.target.dataset.recoverySelect,event.target.value);
  });
  document.addEventListener('keydown', (event) => {
    if (event.target.dataset.phoneticFilter && event.key === 'Escape') {
      event.preventDefault(); event.target.value = ''; filterPhonetics(event.target.dataset.phoneticFilter,'');
    }
    if (event.target.dataset.lemmaFilter && event.key === 'Escape') {
      event.preventDefault(); event.target.value = ''; filterLemmas(event.target.dataset.lemmaFilter,'');
    }
  });
  $('analyze-form').addEventListener('submit', analyze);
  $('dictionary-form').addEventListener('submit', searchDictionary);
  $('sign-search').addEventListener('input', renderSigns);
  $('text-input').addEventListener('input', () => { updateSelection(); updateMissingSignHelp(); });
  $('missing-sign-input').addEventListener('change', updateMissingSignHelp);
  $('cancel-analysis').addEventListener('click', cancelAnalysis);
  $('text-input').addEventListener('keydown', (event) => { if (event.key === 'Enter' && (event.ctrlKey || event.metaKey)) { event.preventDefault(); analyze(); } });
  $('export-json').addEventListener('click', exportJSON);
  $('export-csv').addEventListener('click', exportCSV);
  $('import-button').addEventListener('click', () => $('import-file').click());
  $('import-file').addEventListener('change', (event) => { importText(event.target.files[0]); event.target.value = ''; });
  $('quit-button').addEventListener('click', quit);
  $('close-dialog').addEventListener('click', () => $('entry-dialog').close());
  $('close-dialog-bottom').addEventListener('click', () => $('entry-dialog').close());
  $('entry-dialog').addEventListener('click', (event) => { if (event.target === $('entry-dialog')) { const rect = $('entry-dialog').getBoundingClientRect(); if (event.clientX < rect.left || event.clientX > rect.right || event.clientY < rect.top || event.clientY > rect.bottom) $('entry-dialog').close(); } });
  window.addEventListener('hashchange', () => activateTab(location.hash.slice(1)));

  renderRules();
  activateTab(location.hash.slice(1) || 'analyzer');
  updateActionState();
  pollMetadata();
  api('/api/signs').then((value) => { state.signs = Array.isArray(value) ? value : asArray(value.signs); renderSigns(); }).catch(() => {
    $('syllabary-content').textContent = 'The syllabary could not be loaded. Refresh the window to try again.';
  });
  setInterval(async () => {
    if (state.closed) return;
    try { await api('/api/ping'); showMessage('connection-message', ''); }
    catch { showMessage('connection-message', 'The local application is not responding. If it has closed, reopen the executable.'); }
  }, 30000);
})();
