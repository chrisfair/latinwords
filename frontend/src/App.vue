<script setup>
import { ref, computed, onMounted } from 'vue'

const mode = ref('translate') // 'translate' | 'lookup'
const direction = ref('la-en') // 'la-en' | 'en-la'
const stats = ref(null)

// Paragraph translation state
const paragraphInput = ref('')
const translation = ref(null)
const selectedToken = ref(null)
const engTranslation = ref(null)
const selectedEngToken = ref(null)

// Single-word lookup state
const wordInput = ref('')
const wordResult = ref(null)
const engResult = ref(null)
const engPosFilter = ref('')
const showRaw = ref(false)

// Paradigm drawer state
const paradigm = ref(null)
const paradigmError = ref('')
const selectedGender = ref('M')
const selectedMood = ref('IND')
const selectedVoice = ref('ACTIVE')
const selectedTense = ref('PRES')

function backend() {
  return window.go?.app?.App
}

async function init() {
  const api = backend()
  if (!api) return
  stats.value = await api.Stats()
}

function setDirection(dir) {
  if (direction.value === dir) return
  direction.value = dir
  translation.value = null
  selectedToken.value = null
  engTranslation.value = null
  selectedEngToken.value = null
  wordResult.value = null
  engResult.value = null
  paradigm.value = null
  paradigmError.value = ''
}

async function runTranslate() {
  const api = backend()
  if (!api || !paragraphInput.value.trim()) return
  selectedToken.value = null
  selectedEngToken.value = null
  paradigm.value = null
  paradigmError.value = ''
  if (direction.value === 'en-la') {
    engTranslation.value = await api.TranslateEnglishToLatin(paragraphInput.value)
    translation.value = null
  } else {
    translation.value = await api.TranslateParagraph(paragraphInput.value)
    engTranslation.value = null
  }
}

async function runWordLookup() {
  const api = backend()
  if (!api || !wordInput.value.trim()) return
  paradigm.value = null
  paradigmError.value = ''
  if (direction.value === 'en-la') {
    engResult.value = await api.LookupEnglish(wordInput.value.trim(), engPosFilter.value)
    wordResult.value = null
  } else {
    wordResult.value = await api.LookupWord(wordInput.value.trim())
    engResult.value = null
  }
}

function inspectToken(tok) {
  selectedToken.value = tok
  paradigm.value = null
  paradigmError.value = ''
}

function inspectEngToken(tok) {
  selectedEngToken.value = tok
  paradigm.value = null
  paradigmError.value = ''
}

async function loadParadigmForEntry(entryID) {
  const api = backend()
  if (!api) return
  paradigmError.value = ''
  try {
    const p = await api.GetParadigmForEntry(entryID)
    paradigm.value = p
    selectedGender.value = 'M'
    selectedMood.value = p.default_mood || 'IND'
    selectedVoice.value = p.default_voice || 'ACTIVE'
    selectedTense.value = p.default_tense || 'PRES'
  } catch (err) {
    paradigm.value = null
    paradigmError.value = String(err)
  }
}

const verbMoods = computed(() => {
  if (!paradigm.value?.verb_tables) return []
  const seen = new Map()
  for (const vt of paradigm.value.verb_tables) {
    if (!seen.has(vt.mood)) seen.set(vt.mood, vt.mood_label)
  }
  return Array.from(seen, ([key, label]) => ({ key, label }))
})

const verbVoices = computed(() => {
  if (!paradigm.value?.verb_tables) return []
  const seen = new Map()
  for (const vt of paradigm.value.verb_tables) {
    if (vt.mood === selectedMood.value && !seen.has(vt.voice)) {
      seen.set(vt.voice, vt.voice_label)
    }
  }
  return Array.from(seen, ([key, label]) => ({ key, label }))
})

const verbTenses = computed(() => {
  if (!paradigm.value?.verb_tables) return []
  const seen = new Map()
  for (const vt of paradigm.value.verb_tables) {
    if (vt.mood === selectedMood.value && vt.voice === selectedVoice.value && !seen.has(vt.tense)) {
      seen.set(vt.tense, vt.tense_label)
    }
  }
  return Array.from(seen, ([key, label]) => ({ key, label }))
})

const activeVerbTable = computed(() => {
  if (!paradigm.value?.verb_tables) return null
  return (
    paradigm.value.verb_tables.find(
      (vt) => vt.mood === selectedMood.value && vt.voice === selectedVoice.value && vt.tense === selectedTense.value
    ) ||
    paradigm.value.verb_tables.find((vt) => vt.mood === selectedMood.value) ||
    paradigm.value.verb_tables[0] ||
    null
  )
})

function pickMood(m) {
  selectedMood.value = m
  const voices = verbVoices.value
  if (voices.length > 0 && !voices.some((v) => v.key === selectedVoice.value)) {
    selectedVoice.value = voices[0].key
  }
  const tenses = verbTenses.value
  if (tenses.length > 0 && !tenses.some((t) => t.key === selectedTense.value)) {
    selectedTense.value = tenses[0].key
  }
}

onMounted(init)
</script>

<template>
  <div class="app-shell">
    <header class="app-header">
      <div>
        <h1 class="app-title">LatinWords — Go Whitaker’s WORDS</h1>
        <div class="muted" style="font-size: 0.85rem;">
          Plain-English Latin grammar, full declensions &amp; conjugations, and word-for-word paragraph translation
        </div>
      </div>
      <div v-if="stats" class="stats-bar">
        <span class="pill">{{ stats.entries.toLocaleString() }} dictionary entries</span>
        <span class="pill">{{ stats.inflections.toLocaleString() }} inflection rules</span>
      </div>
    </header>

    <div class="tabs" style="flex-wrap: wrap;">
      <button class="btn" :class="{ active: mode === 'translate' }" @click="mode = 'translate'">
        Paragraph Translator
      </button>
      <button class="btn" :class="{ active: mode === 'lookup' }" @click="mode = 'lookup'">
        Single-Word Dictionary
      </button>
      <div class="dir-toggle">
        <button class="chip-sm" :class="{ active: direction === 'la-en' }" @click="setDirection('la-en')">
          Latin → English
        </button>
        <button class="chip-sm" :class="{ active: direction === 'en-la' }" @click="setDirection('en-la')">
          English → Latin
        </button>
      </div>
      <label v-if="direction === 'la-en'" class="muted" style="margin-left: auto; display: flex; align-items: center; gap: 0.4rem; font-size: 0.82rem;">
        <input v-model="showRaw" type="checkbox" />
        Show raw Whitaker codes
      </label>
    </div>

    <!-- PARAGRAPH TRANSLATOR -->
    <section v-if="mode === 'translate'">
      <div class="card">
        <textarea
          v-model="paragraphInput"
          rows="4"
          :placeholder="direction === 'en-la' ? 'Paste an English sentence or paragraph...' : 'Paste a Latin paragraph...'"
        ></textarea>
        <div style="margin-top: 0.65rem; display: flex; justify-content: space-between; align-items: center; gap: 0.5rem; flex-wrap: wrap;">
          <span class="muted" style="font-size: 0.82rem;">
            {{ direction === 'en-la'
              ? 'Approximate word-for-word Latin lemmas (word order and inflections need manual adjustment). Click any word for paradigms.'
              : 'Click any Latin word below to inspect its grammar and full declension/conjugation.' }}
          </span>
          <button class="btn gold" @click="runTranslate">
            {{ direction === 'en-la' ? 'Translate to Latin' : 'Translate to English' }}
          </button>
        </div>
      </div>

      <div v-if="direction === 'la-en' && translation" class="card">
        <div class="muted" style="font-size: 0.8rem; margin-bottom: 0.35rem;">
          Approximate Word-for-Word English ({{ translation.matched }}/{{ translation.word_count }} words matched)
        </div>
        <div class="approx-box">{{ translation.approximate }}</div>

        <div class="muted" style="font-size: 0.8rem; margin-bottom: 0.45rem;">
          Interactive Interlinear Breakdown (tap any word)
        </div>
        <div class="interlinear-grid">
          <template v-for="(tok, idx) in translation.tokens" :key="idx">
            <button
              v-if="tok.is_word"
              class="tok-chip"
              :class="{ selected: selectedToken === tok }"
              @click="inspectToken(tok)"
            >
              <span class="tok-latin">{{ tok.original }}</span>
              <span class="tok-gloss">{{ tok.gloss }}</span>
            </button>
          </template>
        </div>
      </div>

      <div v-if="direction === 'la-en' && selectedToken" class="card">
        <h3 style="margin: 0 0 0.6rem; color: var(--gold);">
          Word Analysis: {{ selectedToken.original }}
        </h3>
        <div v-if="!selectedToken.analysis.found" class="muted">No dictionary match found.</div>
        <div v-for="(m, idx) in selectedToken.analysis.matches" :key="idx" class="match-card">
          <div style="display: flex; justify-content: space-between; gap: 0.5rem; flex-wrap: wrap; align-items: center;">
            <div>
              <strong>{{ m.lemma }}</strong>
              <span v-if="m.stem_split" class="pill" style="margin-left: 0.45rem; font-size: 0.76rem;">{{ m.stem_split }}</span>
              <span v-if="m.frequency" class="muted" style="margin-left: 0.45rem; font-size: 0.78rem;">({{ m.frequency }})</span>
            </div>
            <button v-if="m.can_inflect && m.entry_id >= 0" class="btn gold" style="padding: 0.25rem 0.65rem; font-size: 0.8rem;" @click="loadParadigmForEntry(m.entry_id)">
              {{ m.pos === 'V' || m.pos === 'VPAR' ? 'Full Conjugation' : 'Full Declension' }}
            </button>
          </div>
          <div class="grammar-bar">{{ m.grammar }}</div>
          <div v-if="m.prefix_meaning" class="muted" style="font-size: 0.82rem; margin-bottom: 0.25rem;">
            <strong>Prefix:</strong> {{ m.prefix_meaning }}
          </div>
          <div v-if="m.enclitic_meaning" class="muted" style="font-size: 0.82rem; margin-bottom: 0.25rem;">
            <strong>Enclitic:</strong> {{ m.enclitic_meaning }}
          </div>
          <div v-if="m.explanation" class="muted" style="font-size: 0.82rem; margin-bottom: 0.35rem;">{{ m.explanation }}</div>
          <div style="font-size: 0.92rem;">{{ m.meaning }}</div>
          <div v-if="showRaw && m.raw_whitaker" class="muted" style="font-size: 0.76rem; margin-top: 0.3rem;">
            Whitaker: <code>{{ m.raw_whitaker }}</code>
          </div>
        </div>
      </div>

      <div v-if="direction === 'en-la' && engTranslation" class="card">
        <div class="muted" style="font-size: 0.8rem; margin-bottom: 0.35rem;">
          Approximate Word-for-Word Latin ({{ engTranslation.matched }}/{{ engTranslation.word_count }} words matched)
        </div>
        <div class="approx-box">{{ engTranslation.approximate }}</div>

        <div class="muted" style="font-size: 0.8rem; margin-bottom: 0.45rem;">
          Interactive Interlinear Breakdown (tap any word)
        </div>
        <div class="interlinear-grid">
          <template v-for="(tok, idx) in engTranslation.tokens" :key="idx">
            <button
              v-if="tok.is_word"
              class="tok-chip"
              :class="{ selected: selectedEngToken === tok, omitted: tok.omitted }"
              @click="inspectEngToken(tok)"
            >
              <span class="tok-latin">{{ tok.original }}</span>
              <span class="tok-gloss">{{ tok.omitted ? '(no article)' : tok.latin }}</span>
            </button>
          </template>
        </div>
      </div>

      <div v-if="direction === 'en-la' && selectedEngToken" class="card">
        <h3 style="margin: 0 0 0.6rem; color: var(--gold);">
          Latin Candidates for: {{ selectedEngToken.original }}
        </h3>
        <div v-if="selectedEngToken.omitted" class="muted">
          {{ selectedEngToken.note || 'Latin has no articles (the / a / an).' }}
        </div>
        <template v-else>
          <div v-if="selectedEngToken.note" class="muted" style="font-size: 0.84rem; margin-bottom: 0.5rem;">
            Note: {{ selectedEngToken.note }}
          </div>
          <div v-if="selectedEngToken.lemma && (!selectedEngToken.lookup || !selectedEngToken.lookup.found)" class="match-card">
            <div style="display: flex; justify-content: space-between; gap: 0.5rem; flex-wrap: wrap; align-items: center;">
              <div>
                <strong>{{ selectedEngToken.lemma }}</strong>
                <span v-if="selectedEngToken.pos_label" class="pill" style="margin-left: 0.45rem; font-size: 0.76rem;">{{ selectedEngToken.pos_label }}</span>
              </div>
              <button v-if="selectedEngToken.can_inflect && selectedEngToken.entry_id >= 0" class="btn gold" style="padding: 0.25rem 0.65rem; font-size: 0.8rem;" @click="loadParadigmForEntry(selectedEngToken.entry_id)">
                {{ selectedEngToken.pos_label?.startsWith('V') ? 'Full Conjugation' : 'Full Declension' }}
              </button>
            </div>
          </div>
          <div v-else-if="!selectedEngToken.lookup || !selectedEngToken.lookup.found" class="muted">
            No Latin dictionary match found.
          </div>
          <div v-for="(m, idx) in (selectedEngToken.lookup?.matches || [])" :key="idx" class="match-card">
            <div style="display: flex; justify-content: space-between; gap: 0.5rem; flex-wrap: wrap; align-items: center;">
              <div>
                <strong>{{ m.lemma }}</strong>
                <span v-if="m.pos_label" class="pill" style="margin-left: 0.45rem; font-size: 0.76rem;">{{ m.pos_label }}</span>
                <span v-if="m.frequency" class="muted" style="margin-left: 0.45rem; font-size: 0.78rem;">({{ m.frequency }})</span>
              </div>
              <button v-if="m.can_inflect && m.entry_id >= 0" class="btn gold" style="padding: 0.25rem 0.65rem; font-size: 0.8rem;" @click="loadParadigmForEntry(m.entry_id)">
                {{ m.pos === 'V' ? 'Full Conjugation' : 'Full Declension' }}
              </button>
            </div>
            <div style="font-size: 0.92rem; margin-top: 0.35rem;">{{ m.meaning }}</div>
          </div>
        </template>
      </div>
    </section>

    <!-- SINGLE-WORD LOOKUP -->
    <section v-else>
      <div class="card">
        <div style="display: flex; gap: 0.5rem; flex-wrap: wrap;">
          <input
            v-model="wordInput"
            type="text"
            style="flex: 1; min-width: 220px;"
            :placeholder="direction === 'en-la' ? 'Enter an English word...' : 'Enter a Latin word...'"
            @keyup.enter="runWordLookup"
          />
          <select v-if="direction === 'en-la'" v-model="engPosFilter" class="pos-select" @change="runWordLookup">
            <option value="">All parts of speech</option>
            <option value="N">Noun</option>
            <option value="V">Verb</option>
            <option value="ADJ">Adjective</option>
            <option value="ADV">Adverb</option>
            <option value="PREP">Preposition</option>
            <option value="CONJ">Conjunction</option>
            <option value="PRON">Pronoun</option>
          </select>
          <button class="btn gold" @click="runWordLookup">Lookup</button>
        </div>
      </div>

      <div v-if="direction === 'la-en' && wordResult" class="card">
        <h3 style="margin: 0 0 0.6rem; color: var(--gold);">Results for {{ wordResult.input }}</h3>
        <div v-if="!wordResult.found" class="muted">No dictionary match found.</div>
        <div v-for="(m, idx) in wordResult.matches" :key="idx" class="match-card">
          <div style="display: flex; justify-content: space-between; gap: 0.5rem; flex-wrap: wrap; align-items: center;">
            <div>
              <strong>{{ m.lemma }}</strong>
              <span v-if="m.stem_split" class="pill" style="margin-left: 0.45rem; font-size: 0.76rem;">{{ m.stem_split }}</span>
            </div>
            <button v-if="m.can_inflect && m.entry_id >= 0" class="btn gold" style="padding: 0.25rem 0.65rem; font-size: 0.8rem;" @click="loadParadigmForEntry(m.entry_id)">
              {{ m.pos === 'V' || m.pos === 'VPAR' ? 'Full Conjugation' : 'Full Declension' }}
            </button>
          </div>
          <div class="grammar-bar">{{ m.grammar }}</div>
          <div v-if="m.prefix_meaning" class="muted" style="font-size: 0.82rem; margin-bottom: 0.25rem;">
            <strong>Prefix:</strong> {{ m.prefix_meaning }}
          </div>
          <div v-if="m.enclitic_meaning" class="muted" style="font-size: 0.82rem; margin-bottom: 0.25rem;">
            <strong>Enclitic:</strong> {{ m.enclitic_meaning }}
          </div>
          <div v-if="m.explanation" class="muted" style="font-size: 0.82rem; margin-bottom: 0.35rem;">{{ m.explanation }}</div>
          <div style="font-size: 0.92rem;">{{ m.meaning }}</div>
          <div v-if="showRaw && m.raw_whitaker" class="muted" style="font-size: 0.76rem; margin-top: 0.3rem;">
            Whitaker: <code>{{ m.raw_whitaker }}</code>
          </div>
        </div>
      </div>

      <div v-if="direction === 'en-la' && engResult" class="card">
        <h3 style="margin: 0 0 0.6rem; color: var(--gold);">Latin matches for {{ engResult.query }}</h3>
        <div v-if="!engResult.found" class="muted">No Latin dictionary match found.</div>
        <div v-for="(m, idx) in engResult.matches" :key="idx" class="match-card">
          <div style="display: flex; justify-content: space-between; gap: 0.5rem; flex-wrap: wrap; align-items: center;">
            <div>
              <strong>{{ m.lemma }}</strong>
              <span v-if="m.pos_label" class="pill" style="margin-left: 0.45rem; font-size: 0.76rem;">{{ m.pos_label }}</span>
              <span v-if="m.frequency" class="muted" style="margin-left: 0.45rem; font-size: 0.78rem;">({{ m.frequency }})</span>
            </div>
            <button v-if="m.can_inflect && m.entry_id >= 0" class="btn gold" style="padding: 0.25rem 0.65rem; font-size: 0.8rem;" @click="loadParadigmForEntry(m.entry_id)">
              {{ m.pos === 'V' ? 'Full Conjugation' : 'Full Declension' }}
            </button>
          </div>
          <div style="font-size: 0.92rem; margin-top: 0.35rem;">{{ m.meaning }}</div>
        </div>
      </div>
    </section>

    <!-- FULL DECLENSION / CONJUGATION PANEL -->
    <section v-if="paradigm" class="card" style="border-color: var(--gold);">
      <div style="display: flex; justify-content: space-between; align-items: baseline; gap: 0.5rem; flex-wrap: wrap;">
        <div>
          <h3 style="margin: 0; color: var(--gold);">{{ paradigm.lemma }} — {{ paradigm.title }}</h3>
          <div class="muted" style="font-size: 0.85rem; margin-top: 0.2rem;">{{ paradigm.meaning }}</div>
        </div>
        <button class="btn" @click="paradigm = null">Close</button>
      </div>

      <!-- Noun -->
      <table v-if="paradigm.kind === 'noun'" class="paradigm-table">
        <thead>
          <tr><th>Case</th><th>Role</th><th>Singular</th><th>Plural</th></tr>
        </thead>
        <tbody>
          <tr v-for="r in paradigm.noun_rows" :key="r.case">
            <td><strong>{{ r.label }}</strong></td>
            <td class="muted">{{ r.role_hint }}</td>
            <td>{{ r.singular }}</td>
            <td>{{ r.plural }}</td>
          </tr>
        </tbody>
      </table>

      <!-- Adjective / Pronoun -->
      <template v-else-if="paradigm.kind === 'adjective' || paradigm.kind === 'pronoun'">
        <div class="ctrl-row" style="margin-top: 0.7rem;">
          <span class="ctrl-label">Gender</span>
          <button
            v-for="g in [{k:'M',l:'Masculine'},{k:'F',l:'Feminine'},{k:'N',l:'Neuter'}]"
            :key="g.k"
            class="chip-sm"
            :class="{ active: selectedGender === g.k }"
            @click="selectedGender = g.k"
          >
            {{ g.l }}
          </button>
        </div>
        <table class="paradigm-table">
          <thead>
            <tr><th>Case</th><th>Role</th><th>Singular</th><th>Plural</th></tr>
          </thead>
          <tbody>
            <tr v-for="r in paradigm.gender_tables[selectedGender]" :key="r.case">
              <td><strong>{{ r.label }}</strong></td>
              <td class="muted">{{ r.role_hint }}</td>
              <td>{{ r.singular }}</td>
              <td>{{ r.plural }}</td>
            </tr>
          </tbody>
        </table>
      </template>

      <!-- Verb -->
      <template v-else-if="paradigm.kind === 'verb' && activeVerbTable">
        <div style="margin-top: 0.75rem;">
          <div class="ctrl-row">
            <span class="ctrl-label">Mood</span>
            <button
              v-for="m in verbMoods"
              :key="m.key"
              class="chip-sm"
              :class="{ active: selectedMood === m.key }"
              @click="pickMood(m.key)"
            >
              {{ m.label }}
            </button>
          </div>
          <div v-if="verbVoices.length > 1" class="ctrl-row">
            <span class="ctrl-label">Voice</span>
            <button
              v-for="v in verbVoices"
              :key="v.key"
              class="chip-sm"
              :class="{ active: selectedVoice === v.key }"
              @click="selectedVoice = v.key"
            >
              {{ v.label }}
            </button>
          </div>
          <div v-if="verbTenses.length > 1" class="ctrl-row">
            <span class="ctrl-label">Tense</span>
            <button
              v-for="t in verbTenses"
              :key="t.key"
              class="chip-sm"
              :class="{ active: selectedTense === t.key }"
              @click="selectedTense = t.key"
            >
              {{ t.label }}
            </button>
          </div>
        </div>
        <div class="grammar-bar">{{ activeVerbTable.explanation }}</div>
        <table class="paradigm-table">
          <thead>
            <tr><th>Person</th><th>Subject</th><th>Latin Form</th></tr>
          </thead>
          <tbody>
            <tr v-for="r in activeVerbTable.rows" :key="r.person">
              <td><strong>{{ r.person }}</strong></td>
              <td class="muted">{{ r.pronoun }}</td>
              <td>{{ r.form }}</td>
            </tr>
          </tbody>
        </table>
      </template>
    </section>

    <div v-if="paradigmError" class="card" style="color: var(--danger);">{{ paradigmError }}</div>
  </div>
</template>
