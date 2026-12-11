(() => {
  'use strict';

  const SETTINGS_KEY = 'boogle.settings';
  const HISTORY_KEY = 'boogle.history';
  const GATEWAY_PORT = '7003';
  const REQUEST_TIMEOUT_MS = 8000;
  const SKELETON_DELAY_MS = 120;
  const MAX_HISTORY = 20;
  const MAX_SUGGESTIONS = 8;
  const MAX_QUERY_WORDS = 10;
  const GUTENBERG = 'https://www.gutenberg.org';
  const REPOSITORY = 'https://github.com/bigdata-devs/stage_3';
  const TEAM = [
    'Tomás Santana Suárez',
    'Carlos Montesdeoca Vega',
    'Aythami Lorenzo Padilla',
    'Javier Ruano Hernández',
    'Alejandro Delgado Valera',
  ];
  const PREFERRED_TAB_LANGUAGES = ['en', 'es', 'fr', 'de'];

  const STOP_WORDS = new Set((
    'a an the and or but in on at to for of with by is are was were be been being have has had do does did ' +
    'will would could should may might shall can it its he she they them his her their this that these those ' +
    'i you we me my your our not no so if then than too very just about also as from into up out off over ' +
    'under again there here when where why how all each every both few more most other some such only own ' +
    'same now new one two three many much well back even still before after between through'
  ).split(' '));

  const ROMAN_NUMERALS = new Set((
    'i ii iii iv v vi vii viii ix x xi xii xiii xiv xv xvi xvii xviii xix xx ' +
    'xxi xxii xxiii xxiv xxv xxvi xxvii xxviii xxix xxx xl l lx lxx lxxx xc c'
  ).split(' '));

  const TRENDING = [
    'sherlock holmes', 'whale', 'alice', 'frankenstein', 'captain ahab', 'christmas spirit',
    'elizabeth darcy', 'dark night storm', 'river raft', 'jane rochester', 'king queen', 'scrooge',
  ];

  const VOCABULARY = [
    ...TRENDING,
    'love', 'death', 'heart', 'night', 'house', 'life', 'sea', 'father', 'mother', 'friend', 'peace', 'water',
    'world', 'time', 'king', 'war', 'ship', 'queen', 'garden', 'letter', 'money', 'church', 'gold', 'horse',
    'journey', 'river', 'history', 'adventure', 'dinner', 'storm', 'soldier', 'winter', 'marriage', 'fortune',
    'mountain', 'forest', 'doctor', 'prison', 'sword', 'captain', 'battle', 'science', 'ocean', 'castle',
    'island', 'wedding', 'tiger', 'monster', 'elephant', 'rabbit', 'telescope', 'volcano', 'balloon',
    'telegraph', 'detective', 'harpoon', 'vampire', 'guillotine', 'locomotive', 'microscope', 'hamlet', 'ahab',
    'ghost', 'holmes', 'old man', 'father mother', 'dark night', 'young lady', 'sea ship', 'love letter',
    'war peace', 'poor child', 'gold money', 'storm sea', 'horse soldier', 'river mountain', 'captain ship',
    'white whale', 'mad hatter', 'ship sea captain', 'dimensions square', 'pride prejudice', 'moby dick',
  ];

  const VOCABULARY_WORDS = [...new Set(VOCABULARY.flatMap((entry) => entry.split(' ')))].sort();

  const MOODS = [
    { id: 'lucky', query: '' },
    { id: 'curious', query: '' },
    { id: 'classic', query: 'whale' },
    { id: 'adventurous', query: 'island' },
    { id: 'romantic', query: 'love' },
    { id: 'mysterious', query: 'ghost' },
    { id: 'scientific', query: 'dimensions square' },
  ];

  const COVER_PALETTES = [
    ['#1d283a', '#1e96f7'],
    ['#0f3d4c', '#20c5c0'],
    ['#1e3a8a', '#38bdf8'],
    ['#134e4a', '#2dd4bf'],
    ['#27235e', '#5b8def'],
    ['#0c4a6e', '#22d3ee'],
    ['#1f2a44', '#0fb3ad'],
  ];

  const MESSAGES = {
    es: {
      searchLabel: 'Buscar',
      searchPlaceholder: 'Busca en la biblioteca de Project Gutenberg',
      searchButton: 'Buscar con Boogle',
      clear: 'Borrar',
      advanced: 'Búsqueda avanzada',
      mood_lucky: 'Voy a tener suerte',
      mood_curious: 'Me siento curioso',
      mood_classic: 'Me siento clásico',
      mood_adventurous: 'Me siento aventurero',
      mood_romantic: 'Me siento romántico',
      mood_mysterious: 'Me siento misterioso',
      mood_scientific: 'Me siento científico',
      offeredIn: 'Boogle ofrecido en:',
      footerPlace: 'Las Palmas de Gran Canaria · ULPGC',
      about: 'Sobre Boogle',
      howItWorks: 'Cómo funciona la búsqueda',
      apiDocs: 'API de búsqueda',
      repository: 'Repositorio',
      privacy: 'Privacidad',
      settings: 'Configuración',
      themeToggle: 'Cambiar entre tema claro y oscuro',
      apps: 'Aplicaciones de Boogle',
      team: 'Equipo bigdata-devs',
      close: 'Cerrar',
      languageTabs: 'Filtrar por idioma',
      tabAll: 'Todo',
      tabMore: 'Más',
      tools: 'Herramientas',
      anyLanguage: 'Cualquier idioma',
      anyYear: 'Cualquier año',
      anyAuthor: 'Cualquier autor',
      authorChip: 'Autor: {a}',
      clearFilters: 'Borrar',
      authorContains: 'El autor contiene…',
      yearExact: 'Año exacto',
      apply: 'Aplicar',
      authorsInResults: 'Autores en estos resultados',
      pageTitle: '{q} - Buscar con Boogle',
      stats: '{n} resultados exactos ({s} segundos)',
      statsOne: '1 resultado ({s} segundos)',
      statsPage: 'Página {page} de {n} resultados ({s} segundos)',
      indexVersion: 'índice v{v}',
      servedBy: 'servido por {node}',
      demoChip: 'demo',
      ignoredNotice: 'No se han tenido en cuenta {words}: Boogle no indexa cifras, letras sueltas, números romanos ni palabras muy comunes.',
      resultsHeading: 'Resultados de búsqueda',
      snippet: 'Libro de {author} en {language}. Nº {id} del catálogo de Project Gutenberg.',
      snippetNoAuthor: 'Libro en {language}, de autor desconocido. Nº {id} del catálogo de Project Gutenberg.',
      unknownAuthor: 'Autor desconocido',
      unknownLanguage: 'idioma desconocido',
      unknownYear: 'Desconocido',
      untitled: 'Sin título',
      chipAuthor: 'Más de {a}',
      chipYear: 'Libros de {y}',
      chipLanguage: 'En {l}',
      aboutResult: 'Sobre este resultado',
      aboutResultSource: 'Este resultado procede del índice invertido de Boogle Engine, construido con el texto completo de los libros de Project Gutenberg.',
      aboutResultPosition: 'Posición {position} de {total}, por relevancia: cuántas veces aparecen en el libro las palabras buscadas.',
      aboutResultId: 'Identificador en Project Gutenberg: {id}',
      copyCurl: 'Copiar como curl',
      copied: 'Copiado al portapapeles',
      openJson: 'Ver JSON',
      previous: 'Anterior',
      next: 'Siguiente',
      pagination: 'Paginación',
      related: 'Búsquedas relacionadas',
      noResults: 'No se ha encontrado ningún libro que contenga todas las palabras de {q}.',
      noResultsFiltered: 'No se ha encontrado ningún libro con {q} y los filtros seleccionados.',
      onlyStopWords: 'Todas las palabras de {q} son demasiado comunes (o son cifras, letras sueltas o números romanos) y Boogle no las indexa.',
      tipsTitle: 'Sugerencias:',
      tipSpelling: 'Comprueba que todas las palabras estén bien escritas.',
      tipFewer: 'Boogle solo devuelve libros que contienen todas las palabras: prueba con menos.',
      tipGeneral: 'Usa palabras más generales. La mayoría de los libros están en inglés.',
      tipStop: 'Las cifras, los signos y palabras como the, and u of no se buscan.',
      removeFilters: 'Quitar los filtros',
      pastEnd: 'No hay más resultados a partir de esta página.',
      backToFirst: 'Volver a la primera página',
      badQueryTitle: 'Revisa tu búsqueda',
      errMissing: 'Escribe al menos una palabra para buscar.',
      errNoWord: 'La búsqueda necesita al menos una palabra con letras: las cifras y los signos no cuentan.',
      errTooMany: 'Puedes buscar como máximo {max} palabras distintas a la vez.',
      errInvalid: 'El servidor ha rechazado la búsqueda: {detail}',
      editQuery: 'Editar la búsqueda',
      loadingIndexTitle: 'El índice se está cargando',
      loadingIndexBody: 'Ninguna instancia de búsqueda tiene todavía una versión del índice. Vuelve a intentarlo en unos segundos.',
      offlineTitle: 'Boogle no responde',
      offlineBody: 'No hemos podido conectar con el gateway de búsqueda en {api}.',
      timeoutHint: 'La petición ha superado el tiempo de espera. Comprueba que el cluster está levantado y que la red llega hasta la máquina del gateway.',
      networkHint: 'Comprueba que el cluster está levantado, que la URL es correcta y que el puerto está abierto en el cortafuegos.',
      serverErrorTitle: 'Algo ha fallado en el cluster',
      serverErrorBody: 'El gateway ha respondido con el estado {status} ({code}).',
      retry: 'Reintentar',
      changeApi: 'Cambiar la URL del gateway',
      tryDemo: 'Probar el modo demo',
      bookBy: 'Libro de {a}',
      book: 'Libro',
      readOnline: 'Leer en Gutenberg',
      downloadText: 'Texto plano',
      factAuthor: 'Autor',
      factYear: 'Publicación',
      factLanguage: 'Idioma',
      factId: 'Nº en Project Gutenberg',
      moreByAuthor: 'Más de {a} con esta búsqueda',
      noMoreByAuthor: 'No hay otros libros de este autor para esta búsqueda.',
      alsoInSearch: 'También en esta búsqueda',
      loading: 'Cargando…',
      sourceLine: 'Datos de {request} · {status} · {ms} ms',
      bookGone: 'Este libro ya no figura como publicado (404).',
      remove: 'Eliminar',
      trendingTitle: 'Tendencias en Boogle',
      keywords: 'Palabras clave',
      author: 'Autor',
      language: 'Idioma',
      year: 'Año',
      reset: 'Restablecer',
      needKeywords: 'La API necesita al menos una palabra clave.',
      demoBanner: 'Modo demo: resultados reales precalculados del corpus (smoke + base), sin conectar con el cluster.',
      demoExit: 'Salir del modo demo',
      demoMissing: 'No se ha encontrado demo-data.js; se usa el cluster.',
      statusOnline: 'Cluster en línea · {languages} idiomas · años {from}–{to}',
      statusOnlineEmpty: 'Cluster en línea · todavía sin libros publicados',
      statusOffline: 'Cluster sin conexión',
      statusDemo: 'Modo demo',
      statusChecking: 'Comprobando el cluster…',
      apiUrl: 'URL del gateway de búsqueda',
      apiUrlHint: 'La máquina infra publica el gateway en el puerto 7003: http://<IP de infra>:7003. Vacío = automático.',
      testConnection: 'Probar',
      testing: 'Probando…',
      testOk: 'Conectado: {languages} idiomas y {years} años distintos publicados.',
      testFail: 'Sin respuesta ({detail}).',
      pageSize: 'Resultados por página',
      theme: 'Tema',
      themeAuto: 'Automático',
      themeLight: 'Claro',
      themeDark: 'Oscuro',
      uiLanguage: 'Idioma de la interfaz',
      demoMode: 'Modo demo',
      demoModeHint: 'Usa respuestas precalculadas del corpus en lugar del cluster. Útil para enseñar la interfaz sin desplegar nada.',
      clearHistory: 'Borrar el historial de búsqueda',
      historyCleared: 'Historial borrado',
      cancel: 'Cancelar',
      save: 'Guardar',
      settingsSaved: 'Configuración guardada',
      appHome: 'Búsqueda',
      appApi: 'Search API',
      appGutenberg: 'Gutenberg',
      appRepo: 'GitHub',
      appHow: 'Ayuda',
      appSettings: 'Ajustes',
      accountSub: 'Big Data · ULPGC · curso 2026-27',
      aboutTagline: 'Buscador de libros de Project Gutenberg',
      aboutTeam: 'Equipo bigdata-devs',
      aboutBody: 'Boogle es la cara visible de <strong>Boogle Engine</strong>, el motor de búsqueda distribuido del proyecto de Big Data del Grado en Ciencia e Ingeniería de Datos de la ULPGC. Cada búsqueda entra por el gateway, que la envía a una de las instancias de búsqueda listas del cluster; los libros se descargan de Project Gutenberg, se indexan en paralelo y se publican para que cualquier instancia pueda responder.',
      howBody: '<p>Boogle busca en un índice invertido construido con el texto completo de cada libro.</p><ul>' +
        '<li><strong>Todas las palabras cuentan.</strong> Un libro aparece solo si contiene todas las palabras de la búsqueda.</li>' +
        '<li><strong>Sin distinguir mayúsculas.</strong> Solo cuentan las letras de la a a la z: <code>Moby-Dick</code> busca <code>moby</code> y <code>dick</code>.</li>' +
        '<li><strong>Palabras ignoradas.</strong> Cifras, letras sueltas, números romanos y palabras muy comunes (<code>the</code>, <code>and</code>, <code>of</code>…) no se indexan. Como máximo, 10 palabras distintas.</li>' +
        '<li><strong>Relevancia.</strong> Primero, los libros en los que las palabras aparecen más veces; a igualdad, el de menor número de Gutenberg.</li>' +
        '<li><strong>Filtros.</strong> Autor (coincidencia parcial), idioma y año de publicación, combinables entre sí.</li>' +
        '<li><strong>Atajo.</strong> Pulsa <code>/</code> en cualquier momento para ir a la caja de búsqueda.</li></ul>',
      privacyBody: '<p>Boogle no usa cookies ni rastreadores. El historial de búsqueda y la configuración se guardan solo en este navegador (localStorage) y puedes borrarlos desde Configuración.</p>' +
        '<p>Las búsquedas solo viajan al gateway del cluster configurado. Las portadas de los libros se piden a gutenberg.org; sin conexión, Boogle dibuja una portada propia.</p>',
    },
    en: {
      searchLabel: 'Search',
      searchPlaceholder: 'Search the Project Gutenberg library',
      searchButton: 'Boogle Search',
      clear: 'Clear',
      advanced: 'Advanced search',
      mood_lucky: "I'm Feeling Lucky",
      mood_curious: "I'm Feeling Curious",
      mood_classic: "I'm Feeling Classic",
      mood_adventurous: "I'm Feeling Adventurous",
      mood_romantic: "I'm Feeling Romantic",
      mood_mysterious: "I'm Feeling Mysterious",
      mood_scientific: "I'm Feeling Scientific",
      offeredIn: 'Boogle offered in:',
      footerPlace: 'Las Palmas de Gran Canaria · ULPGC',
      about: 'About Boogle',
      howItWorks: 'How Search works',
      apiDocs: 'Search API',
      repository: 'Repository',
      privacy: 'Privacy',
      settings: 'Settings',
      themeToggle: 'Switch between light and dark theme',
      apps: 'Boogle apps',
      team: 'bigdata-devs team',
      close: 'Close',
      languageTabs: 'Filter by language',
      tabAll: 'All',
      tabMore: 'More',
      tools: 'Tools',
      anyLanguage: 'Any language',
      anyYear: 'Any year',
      anyAuthor: 'Any author',
      authorChip: 'Author: {a}',
      clearFilters: 'Clear',
      authorContains: 'Author contains…',
      yearExact: 'Exact year',
      apply: 'Apply',
      authorsInResults: 'Authors in these results',
      pageTitle: '{q} - Boogle Search',
      stats: '{n} exact results ({s} seconds)',
      statsOne: '1 result ({s} seconds)',
      statsPage: 'Page {page} of {n} results ({s} seconds)',
      indexVersion: 'index v{v}',
      servedBy: 'served by {node}',
      demoChip: 'demo',
      ignoredNotice: '{words} were left out: Boogle does not index digits, single letters, Roman numerals or very common words.',
      resultsHeading: 'Search results',
      snippet: 'Book by {author} in {language}. Number {id} in the Project Gutenberg catalog.',
      snippetNoAuthor: 'Book in {language} by an unknown author. Number {id} in the Project Gutenberg catalog.',
      unknownAuthor: 'Unknown author',
      unknownLanguage: 'an unknown language',
      unknownYear: 'Unknown',
      untitled: 'Untitled',
      chipAuthor: 'More by {a}',
      chipYear: 'Books from {y}',
      chipLanguage: 'In {l}',
      aboutResult: 'About this result',
      aboutResultSource: 'This result comes from the Boogle Engine inverted index, built from the full text of Project Gutenberg books.',
      aboutResultPosition: 'Position {position} of {total}, by relevance: how often the searched words appear in the book.',
      aboutResultId: 'Project Gutenberg ID: {id}',
      copyCurl: 'Copy as curl',
      copied: 'Copied to clipboard',
      openJson: 'View JSON',
      previous: 'Previous',
      next: 'Next',
      pagination: 'Pagination',
      related: 'Related searches',
      noResults: 'No book contains every word of {q}.',
      noResultsFiltered: 'No book matches {q} with the selected filters.',
      onlyStopWords: 'Every word of {q} is too common (or a digit, single letter or Roman numeral), and Boogle does not index it.',
      tipsTitle: 'Suggestions:',
      tipSpelling: 'Make sure all words are spelled correctly.',
      tipFewer: 'Boogle only returns books that contain every word: try fewer words.',
      tipGeneral: 'Try more general words. Most books are in English.',
      tipStop: 'Digits, punctuation and words such as the, and or of are not searched.',
      removeFilters: 'Remove filters',
      pastEnd: 'There are no more results from this page on.',
      backToFirst: 'Back to the first page',
      badQueryTitle: 'Check your search',
      errMissing: 'Type at least one word to search.',
      errNoWord: 'The search needs at least one word made of letters: digits and punctuation do not count.',
      errTooMany: 'You can search for at most {max} distinct words at a time.',
      errInvalid: 'The server rejected the search: {detail}',
      editQuery: 'Edit the search',
      loadingIndexTitle: 'The index is loading',
      loadingIndexBody: 'No search instance has an index version yet. Try again in a few seconds.',
      offlineTitle: 'Boogle is not responding',
      offlineBody: 'We could not reach the search gateway at {api}.',
      timeoutHint: 'The request timed out. Check that the cluster is up and that the network reaches the gateway machine.',
      networkHint: 'Check that the cluster is up, that the URL is right and that the port is open in the firewall.',
      serverErrorTitle: 'Something went wrong in the cluster',
      serverErrorBody: 'The gateway answered with status {status} ({code}).',
      retry: 'Try again',
      changeApi: 'Change the gateway URL',
      tryDemo: 'Try the demo mode',
      bookBy: 'Book by {a}',
      book: 'Book',
      readOnline: 'Read on Gutenberg',
      downloadText: 'Plain text',
      factAuthor: 'Author',
      factYear: 'Published',
      factLanguage: 'Language',
      factId: 'Project Gutenberg number',
      moreByAuthor: 'More by {a} for this search',
      noMoreByAuthor: 'No other books by this author for this search.',
      alsoInSearch: 'Also in this search',
      loading: 'Loading…',
      sourceLine: 'Data from {request} · {status} · {ms} ms',
      bookGone: 'This book is no longer published (404).',
      remove: 'Remove',
      trendingTitle: 'Trending on Boogle',
      keywords: 'Keywords',
      author: 'Author',
      language: 'Language',
      year: 'Year',
      reset: 'Reset',
      needKeywords: 'The API needs at least one keyword.',
      demoBanner: 'Demo mode: real precomputed results from the corpus (smoke + base), without the cluster.',
      demoExit: 'Leave demo mode',
      demoMissing: 'demo-data.js was not found; using the cluster.',
      statusOnline: 'Cluster online · {languages} languages · years {from}–{to}',
      statusOnlineEmpty: 'Cluster online · no books published yet',
      statusOffline: 'Cluster offline',
      statusDemo: 'Demo mode',
      statusChecking: 'Checking the cluster…',
      apiUrl: 'Search gateway URL',
      apiUrlHint: 'The infra machine publishes the gateway on port 7003: http://<infra IP>:7003. Empty = automatic.',
      testConnection: 'Test',
      testing: 'Testing…',
      testOk: 'Connected: {languages} languages and {years} distinct years published.',
      testFail: 'No answer ({detail}).',
      pageSize: 'Results per page',
      theme: 'Theme',
      themeAuto: 'Automatic',
      themeLight: 'Light',
      themeDark: 'Dark',
      uiLanguage: 'Interface language',
      demoMode: 'Demo mode',
      demoModeHint: 'Uses precomputed answers from the corpus instead of the cluster. Handy to show the interface without deploying anything.',
      clearHistory: 'Clear search history',
      historyCleared: 'History cleared',
      cancel: 'Cancel',
      save: 'Save',
      settingsSaved: 'Settings saved',
      appHome: 'Search',
      appApi: 'Search API',
      appGutenberg: 'Gutenberg',
      appRepo: 'GitHub',
      appHow: 'Help',
      appSettings: 'Settings',
      accountSub: 'Big Data · ULPGC · 2026-27',
      aboutTagline: 'A search engine for Project Gutenberg books',
      aboutTeam: 'bigdata-devs team',
      aboutBody: 'Boogle is the face of <strong>Boogle Engine</strong>, the distributed search engine of the Big Data project of the Data Science and Engineering degree at ULPGC. Every search enters through the gateway, which sends it to one of the ready search instances of the cluster; books are downloaded from Project Gutenberg, indexed in parallel and published so that any instance can answer.',
      howBody: '<p>Boogle searches an inverted index built from the full text of every book.</p><ul>' +
        '<li><strong>Every word counts.</strong> A book appears only if it contains every word of the search.</li>' +
        '<li><strong>Case-insensitive.</strong> Only the letters a to z count: <code>Moby-Dick</code> searches <code>moby</code> and <code>dick</code>.</li>' +
        '<li><strong>Ignored words.</strong> Digits, single letters, Roman numerals and very common words (<code>the</code>, <code>and</code>, <code>of</code>…) are not indexed. At most 10 distinct words.</li>' +
        '<li><strong>Relevance.</strong> Books where the words appear most often come first; ties go to the lowest Gutenberg number.</li>' +
        '<li><strong>Filters.</strong> Author (partial match), language and publication year, combinable.</li>' +
        '<li><strong>Shortcut.</strong> Press <code>/</code> anytime to jump to the search box.</li></ul>',
      privacyBody: '<p>Boogle uses no cookies or trackers. Search history and settings stay in this browser only (localStorage), and you can clear them from Settings.</p>' +
        '<p>Searches only travel to the configured cluster gateway. Book covers are requested from gutenberg.org; without a connection, Boogle draws a cover of its own.</p>',
    },
  };

  const els = {};
  const urlFlags = { demo: null };
  const state = {
    api: null,
    query: emptyQuery(),
    filters: null,
    toolsOpen: false,
    lastSearch: null,
    selectedId: null,
    searchSeq: 0,
    panelSeq: 0,
    searchController: null,
    panelController: null,
    books: new Map(),
  };
  const suggest = { items: [], active: -1, typed: '' };
  const lucky = { index: 0, timer: null };
  let settings = loadSettings();
  let popover = null;

  function emptyQuery() {
    return { q: '', author: '', language: '', year: '', start: 0 };
  }

  function escapeHtml(value) {
    const entities = { '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' };
    return String(value ?? '').replace(/[&<>"']/g, (character) => entities[character]);
  }

  function icon(name, extraClass = '') {
    return `<svg class="i ${extraClass}" aria-hidden="true"><use href="#i-${name}"/></svg>`;
  }

  function lensGlyph(className) {
    return `<svg class="${className}" aria-hidden="true"><use href="#lens"/></svg>`;
  }

  function readStore(key, fallback) {
    try {
      const raw = localStorage.getItem(key);
      return raw === null ? fallback : JSON.parse(raw);
    } catch (error) {
      return fallback;
    }
  }

  function writeStore(key, value) {
    try {
      localStorage.setItem(key, JSON.stringify(value));
    } catch (error) {
      return;
    }
  }

  function randomItem(items) {
    return items[Math.floor(Math.random() * items.length)];
  }

  function capitalize(text) {
    return text ? text.charAt(0).toLocaleUpperCase(locale()) + text.slice(1) : text;
  }

  function t(key, vars = {}) {
    const template = MESSAGES[settings.language]?.[key] ?? MESSAGES.en[key] ?? key;
    return template.replace(/\{(\w+)\}/g, (match, name) => (name in vars ? vars[name] : match));
  }

  function locale() {
    return settings.language === 'en' ? 'en-GB' : 'es-ES';
  }

  function formatNumber(value, options) {
    return new Intl.NumberFormat(locale(), options).format(value);
  }

  function formatList(items) {
    try {
      return new Intl.ListFormat(locale(), { style: 'long', type: 'conjunction' }).format(items);
    } catch (error) {
      return items.join(', ');
    }
  }

  function tokenize(text) {
    return String(text).toLowerCase().split(/[^a-z]+/).filter(Boolean);
  }

  function isIndexable(word) {
    return word.length > 1 && !STOP_WORDS.has(word) && !ROMAN_NUMERALS.has(word);
  }

  function analyzeQuery(text) {
    const distinct = [...new Set(tokenize(text))];
    return {
      distinct,
      terms: distinct.filter(isIndexable),
      ignored: distinct.filter((word) => !isIndexable(word)),
      numbers: [...new Set(String(text).match(/\d+/g) || [])],
    };
  }

  function termsKey(terms) {
    return [...new Set(terms)].sort().join(' ');
  }

  function isKnown(value) {
    return Boolean(value) && String(value).toLowerCase() !== 'unknown';
  }

  function authorNames(author) {
    return isKnown(author) ? String(author).split(/\s*;\s*/).filter(Boolean) : [];
  }

  function authorName(author) {
    const names = authorNames(author);
    return names.length ? formatList(names) : t('unknownAuthor');
  }

  function firstAuthor(author) {
    return authorNames(author)[0] || '';
  }

  function languageCodes(language) {
    return String(language || '').split(',').map((code) => code.trim()).filter(isKnown);
  }

  function languageName(language, capitalized = false) {
    const codes = languageCodes(language);
    if (!codes.length) {
      return capitalized ? capitalize(t('unknownLanguage')) : t('unknownLanguage');
    }
    const names = codes.map(displayLanguage);
    const text = formatList(names);
    return capitalized ? capitalize(text) : text;
  }

  function displayLanguage(code) {
    try {
      return new Intl.DisplayNames([locale()], { type: 'language' }).of(code) || code;
    } catch (error) {
      return code;
    }
  }

  function displayTitle(title) {
    return isKnown(title) ? String(title) : t('untitled');
  }

  function highlight(text, terms) {
    const escaped = escapeHtml(text);
    if (!terms.length) {
      return escaped;
    }
    const pattern = new RegExp(`\\b(${terms.join('|')})\\b`, 'gi');
    return escaped.replace(pattern, '<b>$1</b>');
  }

  function gutenbergUrl(id) {
    return `${GUTENBERG}/ebooks/${id}`;
  }

  function readUrl(id) {
    return `${GUTENBERG}/ebooks/${id}.html.images`;
  }

  function textUrl(id) {
    return `${GUTENBERG}/ebooks/${id}.txt.utf-8`;
  }

  function coverUrl(id) {
    return `${GUTENBERG}/cache/epub/${id}/pg${id}.cover.medium.jpg`;
  }

  function paletteStyle(id) {
    const [from, to] = COVER_PALETTES[Math.abs(Number(id) || 0) % COVER_PALETTES.length];
    return `--c1:${from};--c2:${to}`;
  }

  function initialOf(title) {
    const match = displayTitle(title).match(/[A-Za-zÀ-ÿ0-9]/);
    return match ? match[0].toUpperCase() : '?';
  }

  function coverImage(book) {
    return `<img class="cover-img" src="${coverUrl(Number(book.book_id))}" alt="" loading="lazy" decoding="async" referrerpolicy="no-referrer" data-cover>`;
  }

  function miniCover(book, className = '') {
    return `<span class="cover ${className}" style="${paletteStyle(book.book_id)}" aria-hidden="true">` +
      `<span class="cover-letter">${escapeHtml(initialOf(book.title))}</span>${lensGlyph('cover-lens')}${coverImage(book)}</span>`;
  }

  function fullCover(book) {
    return `<div class="cover cover-full" style="${paletteStyle(book.book_id)}" aria-hidden="true">` +
      `<div class="cover-title">${escapeHtml(displayTitle(book.title))}</div>` +
      `<div class="cover-author">${escapeHtml(authorName(book.author))}</div>${lensGlyph('cover-lens')}${coverImage(book)}</div>`;
  }

  function onCoverLoaded(event) {
    const image = event.target;
    if (!(image instanceof HTMLImageElement) || !image.matches('[data-cover]')) {
      return;
    }
    if (image.naturalWidth > 20) {
      image.classList.add('is-loaded');
      image.parentElement.classList.add('has-image');
    } else {
      image.remove();
    }
  }

  function onCoverFailed(event) {
    if (event.target instanceof HTMLImageElement && event.target.matches('[data-cover]')) {
      event.target.remove();
    }
  }

  /* ---------- settings ---------- */

  function loadSettings() {
    const defaults = { apiBase: '', pageSize: 10, theme: 'auto', language: 'en', demo: false };
    return { ...defaults, ...readStore(SETTINGS_KEY, {}) };
  }

  function saveSettings() {
    writeStore(SETTINGS_KEY, settings);
  }

  function defaultApiBase() {
    const isHttp = location.protocol === 'http:' || location.protocol === 'https:';
    if (isHttp && location.port === GATEWAY_PORT) {
      return location.origin;
    }
    const host = isHttp && location.hostname ? location.hostname : 'localhost';
    return `http://${host}:${GATEWAY_PORT}`;
  }

  function apiBase() {
    return (settings.apiBase || defaultApiBase()).replace(/\/+$/, '');
  }

  function apiDocsUrl() {
    return `${apiBase()}/swagger/search/index.html`;
  }

  function isDemo() {
    return urlFlags.demo ?? Boolean(settings.demo);
  }

  function consumeUrlFlags() {
    const params = new URLSearchParams(location.search);
    if (params.has('api')) {
      settings.apiBase = (params.get('api') || '').trim();
      saveSettings();
      params.delete('api');
      const rest = params.toString();
      history.replaceState(null, '', location.pathname + (rest ? `?${rest}` : ''));
    }
    if (params.has('demo')) {
      urlFlags.demo = !['0', 'false', 'no', 'off'].includes((params.get('demo') || '').toLowerCase());
    }
  }

  /* ---------- APIs ---------- */

  function abortError() {
    return new DOMException('Aborted', 'AbortError');
  }

  function createHttpApi(baseUrl) {
    const base = baseUrl.replace(/\/+$/, '');

    async function get(path, externalSignal) {
      const controller = new AbortController();
      const url = base + path;
      const started = performance.now();
      let timedOut = false;
      const timer = setTimeout(() => {
        timedOut = true;
        controller.abort();
      }, REQUEST_TIMEOUT_MS);
      const forwardAbort = () => controller.abort();
      externalSignal?.addEventListener('abort', forwardAbort, { once: true });
      try {
        const response = await fetch(url, { signal: controller.signal, headers: { Accept: 'application/json' }, cache: 'no-store' });
        const body = await response.json().catch(() => null);
        const meta = {
          url,
          path,
          elapsedMs: performance.now() - started,
          indexVersion: response.headers.get('X-Index-Version'),
          servedBy: response.headers.get('X-Served-By'),
        };
        return { ok: response.ok, status: response.status, body, meta };
      } catch (error) {
        if (externalSignal?.aborted) {
          throw abortError();
        }
        return { ok: false, status: 0, body: null, meta: { url, path, elapsedMs: performance.now() - started, timedOut } };
      } finally {
        clearTimeout(timer);
        externalSignal?.removeEventListener('abort', forwardAbort);
      }
    }

    return {
      mode: 'http',
      base,
      search: (params, signal) => get(`/search?${params}`, signal),
      filters: (signal) => get('/search/filters', signal),
      book: (id, signal) => get(`/books/${encodeURIComponent(id)}`, signal),
    };
  }

  function createDemoApi(data) {
    const books = data.books || {};
    const answers = new Map(Object.entries(data.queries || {}).map(([key, answer]) => [termsKey(key.split(' ')), answer]));
    const catalog = Object.values(books);
    const languages = [...new Set(catalog.flatMap((book) => languageCodes(book.language)))].sort();
    const years = [...new Set(catalog.map((book) => book.year).filter(Boolean))].sort((a, b) => a - b);

    function bookResult(id) {
      const book = books[id];
      return book ? { book_id: Number(id), title: book.title, author: book.author, language: book.language, year: book.year } : null;
    }

    function reply(path, status, body, signal) {
      const started = performance.now();
      return new Promise((resolve, reject) => {
        const timer = setTimeout(() => {
          const meta = { url: `demo:${path}`, path, elapsedMs: performance.now() - started, indexVersion: null, servedBy: null, demo: true };
          resolve({ ok: status < 400, status, body, meta });
        }, 60 + Math.random() * 160);
        signal?.addEventListener('abort', () => {
          clearTimeout(timer);
          reject(abortError());
        }, { once: true });
      });
    }

    function scanCatalog(terms) {
      return Object.entries(books)
        .map(([id, book]) => {
          const words = tokenize(`${book.title} ${book.author}`);
          const score = terms.reduce((sum, term) => sum + words.filter((word) => word === term).length, 0);
          return { id: Number(id), score, matchesAll: terms.every((term) => words.includes(term)) };
        })
        .filter((entry) => entry.matchesAll)
        .sort((a, b) => b.score - a.score || a.id - b.id)
        .map((entry) => entry.id);
    }

    function rank(terms) {
      const answer = answers.get(termsKey(terms));
      return answer ? answer.results.filter((id) => books[id]) : scanCatalog(terms);
    }

    function matchesFilters(book, filters) {
      const authorOk = !filters.author || book.author.toLowerCase().includes(filters.author.toLowerCase());
      const languageOk = !filters.language || languageCodes(book.language).includes(filters.language.toLowerCase());
      const yearOk = !filters.year || String(book.year) === String(Number(filters.year));
      return authorOk && languageOk && yearOk;
    }

    function echoedFilters(filters) {
      const echoed = {};
      if (filters.author) echoed.author = filters.author;
      if (filters.language) echoed.language = filters.language;
      if (filters.year) echoed.year = Number(filters.year);
      return echoed;
    }

    function search(paramString, signal) {
      const params = new URLSearchParams(paramString);
      const path = `/search?${paramString}`;
      const q = (params.get('q') || '').trim();
      if (!q) {
        return reply(path, 400, { error: 'missing_parameter', message: 'query parameter "q" is required' }, signal);
      }
      const analysis = analyzeQuery(q);
      if (!analysis.distinct.length || analysis.distinct.length > MAX_QUERY_WORDS) {
        return reply(path, 400, { error: 'invalid_parameter', message: 'query parameter "q" is not valid' }, signal);
      }
      const filters = { author: params.get('author') || '', language: params.get('language') || '', year: params.get('year') || '' };
      const matching = (analysis.terms.length ? rank(analysis.terms) : []).map(bookResult).filter((book) => book && matchesFilters(book, filters));
      const offset = Math.max(0, Number(params.get('offset')) || 0);
      const limit = Math.min(100, Math.max(1, Number(params.get('limit')) || 20));
      const body = { query: q, filters: echoedFilters(filters), total: matching.length, offset, limit, results: matching.slice(offset, offset + limit) };
      return reply(path, 200, body, signal);
    }

    function book(id, signal) {
      const result = bookResult(id);
      const path = `/books/${id}`;
      return result
        ? reply(path, 200, result, signal)
        : reply(path, 404, { error: 'book_not_found', message: `no published book with ID ${id}` }, signal);
    }

    return {
      mode: 'demo',
      base: apiBase(),
      search,
      filters: (signal) => reply('/search/filters', 200, { languages, years }, signal),
      book,
    };
  }

  function loadDemoData() {
    if (window.BOOGLE_DEMO_DATA) {
      return Promise.resolve(window.BOOGLE_DEMO_DATA);
    }
    return new Promise((resolve, reject) => {
      const script = document.createElement('script');
      script.src = 'demo-data.js';
      script.onload = () => (window.BOOGLE_DEMO_DATA ? resolve(window.BOOGLE_DEMO_DATA) : reject(new Error('empty demo data')));
      script.onerror = () => reject(new Error('demo data not found'));
      document.head.append(script);
    });
  }

  async function rebuildApi() {
    let demoActive = isDemo();
    if (demoActive) {
      try {
        state.api = createDemoApi(await loadDemoData());
      } catch (error) {
        demoActive = false;
        showToast(t('demoMissing'));
      }
    }
    if (!demoActive) {
      state.api = createHttpApi(apiBase());
    }
    els.demoBanner.hidden = !demoActive;
    state.filters = null;
    updateLinks();
    loadFilters();
  }

  function loadFilters() {
    const api = state.api;
    setClusterStatus('checking');
    api.filters().then((response) => {
      if (api !== state.api) {
        return;
      }
      state.filters = response.ok && response.body ? normalizeFilters(response.body) : null;
      setClusterStatus(api.mode === 'demo' ? 'demo' : response.ok ? 'online' : 'offline');
      if (document.body.classList.contains('view-results')) {
        renderTabs();
        renderTools();
      }
    });
  }

  function normalizeFilters(body) {
    return {
      languages: Array.isArray(body.languages) ? body.languages : [],
      years: Array.isArray(body.years) ? body.years.map(Number).filter(Boolean) : [],
    };
  }

  function setClusterStatus(status) {
    const element = els.clusterStatus;
    element.className = `cluster-status is-${status}`;
    const label = element.querySelector('.label');
    const filters = state.filters;
    if (status === 'online' && filters?.years.length) {
      label.textContent = t('statusOnline', {
        languages: filters.languages.length,
        from: filters.years[0],
        to: filters.years[filters.years.length - 1],
      });
      return;
    }
    const keys = { online: 'statusOnlineEmpty', offline: 'statusOffline', demo: 'statusDemo', checking: 'statusChecking' };
    label.textContent = t(keys[status]);
  }

  /* ---------- history ---------- */

  function readHistory() {
    const entries = readStore(HISTORY_KEY, []);
    return Array.isArray(entries) ? entries.filter((entry) => typeof entry === 'string') : [];
  }

  function addToHistory(query) {
    const lower = query.toLowerCase();
    const entries = readHistory().filter((entry) => entry.toLowerCase() !== lower);
    writeStore(HISTORY_KEY, [query, ...entries].slice(0, MAX_HISTORY));
  }

  function removeFromHistory(query) {
    writeStore(HISTORY_KEY, readHistory().filter((entry) => entry !== query));
  }

  /* ---------- routing ---------- */

  function readQueryFromLocation() {
    const params = new URLSearchParams(location.search);
    return {
      q: (params.get('q') || '').trim(),
      author: (params.get('author') || '').trim(),
      language: (params.get('language') || '').trim().toLowerCase(),
      year: (params.get('year') || '').trim(),
      start: Math.max(0, parseInt(params.get('start') || '0', 10) || 0),
    };
  }

  function urlFor(query) {
    const params = new URLSearchParams();
    if (query.q) params.set('q', query.q);
    if (query.author) params.set('author', query.author);
    if (query.language) params.set('language', query.language);
    if (query.year) params.set('year', query.year);
    if (query.start) params.set('start', String(query.start));
    if (urlFlags.demo !== null) params.set('demo', urlFlags.demo ? '1' : '0');
    const search = params.toString();
    return location.pathname + (search ? `?${search}` : '');
  }

  function navigate(query, { replace = false } = {}) {
    closePopover();
    hideSuggestions();
    const url = urlFor({ ...emptyQuery(), ...query });
    if (replace) {
      history.replaceState(null, '', url);
    } else {
      history.pushState(null, '', url);
    }
    route();
  }

  function applyPatch(patch) {
    navigate({ ...state.query, start: 0, ...patch });
  }

  function hasFilters(query) {
    return Boolean(query.author || query.language || query.year);
  }

  function route() {
    state.query = readQueryFromLocation();
    if (state.query.q) {
      showResults(state.query);
    } else {
      showHome();
    }
  }

  function setView(view) {
    const isHome = view === 'home';
    document.body.classList.toggle('view-home', isHome);
    document.body.classList.toggle('view-results', !isHome);
    els.home.hidden = !isHome;
    els.serp.hidden = isHome;
    const slot = isHome ? els.homeSearchSlot : els.topbarSearch;
    if (els.searchbox.parentElement !== slot) {
      slot.append(els.searchbox);
    }
  }

  function showHome() {
    state.searchController?.abort();
    state.panelController?.abort();
    setView('home');
    els.input.value = '';
    updateSearchboxControls();
    els.main.innerHTML = '';
    els.side.innerHTML = '';
    document.title = 'Boogle';
    if (window.matchMedia('(pointer: fine)').matches) {
      els.input.focus({ preventScroll: true });
    }
  }

  /* ---------- search ---------- */

  function searchParams(query, overrides = {}) {
    const merged = { ...query, ...overrides };
    const params = new URLSearchParams({ q: merged.q });
    if (merged.author) params.set('author', merged.author);
    if (merged.language) params.set('language', merged.language);
    if (merged.year) params.set('year', merged.year);
    params.set('offset', String(merged.start || 0));
    params.set('limit', String(merged.limit || settings.pageSize));
    return params;
  }

  async function showResults(query) {
    setView('results');
    els.input.value = query.q;
    updateSearchboxControls();
    document.title = t('pageTitle', { q: query.q });
    addToHistory(query.q);
    renderTabs();
    renderTools();
    const sequence = ++state.searchSeq;
    state.searchController?.abort();
    const controller = new AbortController();
    state.searchController = controller;
    const skeletonTimer = setTimeout(renderSkeleton, SKELETON_DELAY_MS);
    progressStart();
    const params = searchParams(query);
    let response;
    try {
      response = await state.api.search(params.toString(), controller.signal);
    } catch (error) {
      if (error.name === 'AbortError') {
        return;
      }
      response = { ok: false, status: 0, body: null, meta: {} };
    } finally {
      clearTimeout(skeletonTimer);
      if (sequence === state.searchSeq) {
        progressDone();
      }
    }
    if (sequence !== state.searchSeq) {
      return;
    }
    state.lastSearch = { query, params, response };
    window.scrollTo({ top: 0 });
    if (response.ok) {
      renderResults(query, response);
    } else {
      renderSearchError(query, response);
    }
  }

  function submitQuery(text, { keepFilters = true } = {}) {
    const q = text.trim();
    if (!q) {
      els.input.focus();
      return;
    }
    hideSuggestions();
    if (window.matchMedia('(pointer: coarse)').matches) {
      els.input.blur();
    }
    const inResults = document.body.classList.contains('view-results');
    const base = keepFilters && inResults ? state.query : emptyQuery();
    navigate({ ...base, q, start: 0 });
  }

  function retrySearch() {
    if (state.query.q) {
      showResults(state.query);
    }
  }

  /* ---------- rendering: results ---------- */

  function renderSkeleton() {
    const item = '<div class="skeleton-item"><div class="skeleton-line" style="width:34%"></div>' +
      '<div class="skeleton-line" style="width:62%;height:18px"></div><div class="skeleton-line" style="width:94%"></div>' +
      '<div class="skeleton-line" style="width:72%"></div></div>';
    els.main.innerHTML = `<div class="stats">&nbsp;</div><div class="skeleton" aria-hidden="true">${item.repeat(5)}</div>`;
    els.side.innerHTML = '';
  }

  function renderResults(query, response) {
    const body = response.body || {};
    const results = Array.isArray(body.results) ? body.results : [];
    const total = Number(body.total) || 0;
    const analysis = analyzeQuery(query.q);
    results.forEach((book) => state.books.set(Number(book.book_id), book));
    const parts = [renderStats(query, total, response.meta), renderIgnoredNotice(analysis)];
    if (!results.length) {
      parts.push(renderEmpty(query, analysis, total));
      els.main.innerHTML = parts.join('');
      els.side.innerHTML = '';
      return;
    }
    const items = results.map((book, index) => renderResult(book, index, query, analysis)).join('');
    parts.push(`<h2 class="sr-only">${escapeHtml(t('resultsHeading'))}</h2><div class="results">${items}</div>`);
    parts.push(renderPager(query, total), renderRelated(query, results, analysis));
    els.main.innerHTML = parts.join('');
    selectBook(results[0]);
  }

  function renderStats(query, total, meta = {}) {
    const seconds = formatNumber((meta.elapsedMs || 0) / 1000, { minimumFractionDigits: 2, maximumFractionDigits: 2 });
    const count = formatNumber(total);
    const page = Math.floor(query.start / settings.pageSize) + 1;
    let text = t('stats', { n: count, s: seconds });
    if (total === 1) {
      text = t('statsOne', { s: seconds });
    } else if (page > 1) {
      text = t('statsPage', { page, n: count, s: seconds });
    }
    const chips = [];
    if (meta.indexVersion) chips.push(`<span class="meta-chip">${icon('cluster', 'i-sm')}${escapeHtml(t('indexVersion', { v: meta.indexVersion }))}</span>`);
    if (meta.servedBy) chips.push(`<span class="meta-chip">${escapeHtml(t('servedBy', { node: meta.servedBy }))}</span>`);
    if (meta.demo) chips.push(`<span class="meta-chip">${escapeHtml(t('demoChip'))}</span>`);
    return `<div class="stats" id="stats">${escapeHtml(text)}${chips.join('')}</div>`;
  }

  function renderIgnoredNotice(analysis) {
    const words = [...analysis.ignored, ...analysis.numbers];
    if (!words.length || !analysis.terms.length) {
      return '';
    }
    const list = formatList(words.map((word) => `«${word}»`));
    return `<p class="notice">${escapeHtml(t('ignoredNotice', { words: list }))}</p>`;
  }

  function renderResult(book, index, query, analysis) {
    const id = Number(book.book_id);
    const terms = analysis.terms;
    const year = Number(book.year) || 0;
    const language = escapeHtml(languageName(book.language));
    const snippet = authorNames(book.author).length
      ? t('snippet', { author: `<b>${highlight(authorName(book.author), terms)}</b>`, language, id })
      : t('snippetNoAuthor', { language, id });
    const chips = resultChips(book, query);
    return `<article class="result">
      <div class="result-body">
        <div class="r-source">
          <span class="r-favicon">${icon('book')}</span>
          <div class="r-origin"><div class="r-site">Project Gutenberg</div><cite class="r-cite">https://www.gutenberg.org › ebooks › ${id}</cite></div>
          <button type="button" class="icon-button r-more" data-about="${index}" aria-haspopup="true" aria-expanded="false" aria-label="${escapeHtml(t('aboutResult'))}">${icon('more')}</button>
        </div>
        <h3 class="r-title"><a href="${gutenbergUrl(id)}" data-book="${id}" target="_blank" rel="noopener">${highlight(displayTitle(book.title), terms)}</a></h3>
        <p class="r-snippet">${year ? `<span class="r-date">${year} — </span>` : ''}${snippet}</p>
        ${chips ? `<div class="r-chips">${chips}</div>` : ''}
      </div>
      <span data-book="${id}">${miniCover(book, 'r-thumb')}</span>
    </article>`;
  }

  function patchButton(className, iconName, label, patch) {
    return `<button type="button" class="${className}" data-apply="${escapeHtml(JSON.stringify(patch))}" title="${escapeHtml(label)}">` +
      `${iconName ? icon(iconName) : ''}<span class="${className}-label">${escapeHtml(label)}</span></button>`;
  }

  function resultChips(book, query) {
    const chips = [];
    const author = firstAuthor(book.author);
    const language = languageCodes(book.language)[0];
    if (author && !query.author) chips.push(patchButton('r-chip', 'person', t('chipAuthor', { a: author }), { author }));
    if (Number(book.year) && !query.year) chips.push(patchButton('r-chip', 'calendar', t('chipYear', { y: book.year }), { year: String(book.year) }));
    if (language && !query.language) chips.push(patchButton('r-chip', 'translate', t('chipLanguage', { l: displayLanguage(language) }), { language }));
    return chips.join('');
  }

  function renderEmpty(query, analysis, total) {
    if (query.start > 0 && total > 0) {
      return `<div class="empty"><p>${escapeHtml(t('pastEnd'))}</p>${patchButton('btn-outline', '', t('backToFirst'), { start: 0 })}</div>`;
    }
    const quoted = `<b>${escapeHtml(query.q)}</b>`;
    let lead = hasFilters(query) ? t('noResultsFiltered', { q: quoted }) : t('noResults', { q: quoted });
    if (!analysis.terms.length) {
      lead = t('onlyStopWords', { q: quoted });
    }
    const tips = ['tipSpelling', 'tipFewer', 'tipGeneral', 'tipStop'].map((key) => `<li>${escapeHtml(t(key))}</li>`).join('');
    const clear = hasFilters(query) ? patchButton('btn-outline', '', t('removeFilters'), { author: '', language: '', year: '' }) : '';
    return `<div class="empty"><p>${lead}</p><p>${escapeHtml(t('tipsTitle'))}</p><ul>${tips}</ul>${clear}</div>`;
  }

  function stateBlock(kind, title, bodyHtml, actions) {
    const buttons = actions.map(([action, label, primary]) =>
      `<button type="button" class="${primary ? 'btn-primary' : 'btn-outline'}" data-action="${action}">${escapeHtml(label)}</button>`).join('');
    return `<div class="state"><svg class="state-art ${kind === 'warning' ? 'is-warning' : ''}" aria-hidden="true"><use href="#lens"/></svg>` +
      `<div><h2>${escapeHtml(title)}</h2>${bodyHtml}<div class="state-actions">${buttons}</div></div></div>`;
  }

  function badQueryMessage(query, body) {
    const analysis = analyzeQuery(query.q);
    if (body?.error === 'missing_parameter') return t('errMissing');
    if (!analysis.distinct.length) return t('errNoWord');
    if (analysis.distinct.length > MAX_QUERY_WORDS) return t('errTooMany', { max: MAX_QUERY_WORDS });
    return t('errInvalid', { detail: body?.message || body?.error || '400' });
  }

  function renderSearchError(query, response) {
    els.side.innerHTML = '';
    const { status, body, meta = {} } = response;
    let html;
    if (status === 400) {
      html = stateBlock('warning', t('badQueryTitle'), `<p>${escapeHtml(badQueryMessage(query, body))}</p>`, [['focus', t('editQuery'), true]]);
    } else if (status === 503) {
      html = stateBlock('warning', t('loadingIndexTitle'), `<p>${escapeHtml(t('loadingIndexBody'))}</p>`, [['retry', t('retry'), true]]);
    } else if (status === 0) {
      const api = `<code>${escapeHtml(state.api.base)}</code>`;
      const hint = escapeHtml(meta.timedOut ? t('timeoutHint') : t('networkHint'));
      html = stateBlock('offline', t('offlineTitle'), `<p>${t('offlineBody', { api })}</p><p>${hint}</p>`,
        [['retry', t('retry'), true], ['settings', t('changeApi')], ['demo', t('tryDemo')]]);
    } else {
      const detail = escapeHtml(t('serverErrorBody', { status, code: body?.error || 'unknown' }));
      html = stateBlock('offline', t('serverErrorTitle'), `<p>${detail}</p>`, [['retry', t('retry'), true]]);
    }
    els.main.innerHTML = html;
  }

  /* ---------- rendering: pager and related ---------- */

  function pagerLetter(letter, colorClass) {
    return `<span class="pager-letter ${colorClass}">${letter}</span>`;
  }

  function pagerLink(page, className, letterHtml, labelHtml) {
    const href = escapeHtml(urlFor({ ...state.query, start: (page - 1) * settings.pageSize }));
    return `<a class="pager-col ${className}" href="${href}" data-page="${page}">${letterHtml}<span class="pager-label">${labelHtml}</span></a>`;
  }

  function pagerStatic(letterHtml, className = '') {
    return `<span class="pager-col is-static ${className}">${letterHtml}<span class="pager-label"></span></span>`;
  }

  function renderPager(query, total) {
    const size = settings.pageSize;
    const pages = Math.ceil(total / size);
    if (pages <= 1) {
      return '';
    }
    const current = Math.floor(query.start / size) + 1;
    const first = Math.max(1, Math.min(current - 5, pages - 9));
    const last = Math.min(pages, first + 9);
    const columns = [current > 1
      ? pagerLink(current - 1, 'pager-prev', pagerLetter('B', 'c1'), `${icon('prev')}${escapeHtml(t('previous'))}`)
      : pagerStatic(pagerLetter('B', 'c1'))];
    for (let page = first; page <= last; page += 1) {
      columns.push(page === current
        ? `<span class="pager-col is-current is-static" aria-current="page">${pagerLetter('o', 'c1')}<span class="pager-label">${page}</span></span>`
        : pagerLink(page, '', pagerLetter('o', 'c2'), String(page)));
    }
    columns.push(pagerStatic(pagerLetter('g', 'c3')), pagerStatic(pagerLetter('l', 'c1')));
    columns.push(current < pages
      ? pagerLink(current + 1, 'pager-next', pagerLetter('e', 'c2'), `${escapeHtml(t('next'))}${icon('next')}`)
      : pagerStatic(pagerLetter('e', 'c2')));
    return `<nav class="pager" aria-label="${escapeHtml(t('pagination'))}">${columns.join('')}</nav>`;
  }

  function relatedItem(labelHtml, patch) {
    return `<button type="button" class="related-item" data-apply="${escapeHtml(JSON.stringify(patch))}">${icon('search')}<span>${labelHtml}</span></button>`;
  }

  function boldNewWords(text, terms) {
    return text.split(' ').map((word) => (terms.includes(word) ? escapeHtml(word) : `<b>${escapeHtml(word)}</b>`)).join(' ');
  }

  function renderRelated(query, results, analysis) {
    const items = [];
    const seen = new Set([query.q.toLowerCase()]);
    if (!query.author) {
      const authors = [...new Set(results.map((book) => firstAuthor(book.author)).filter(Boolean))].slice(0, 4);
      authors.forEach((author) => items.push(relatedItem(`${escapeHtml(query.q)} <b>${escapeHtml(author)}</b>`, { author })));
    }
    const reset = { author: '', language: '', year: '' };
    VOCABULARY
      .filter((entry) => !seen.has(entry) && tokenize(entry).some((word) => analysis.terms.includes(word)))
      .slice(0, 3)
      .forEach((entry) => {
        seen.add(entry);
        items.push(relatedItem(boldNewWords(entry, analysis.terms), { ...reset, q: entry }));
      });
    TRENDING.filter((entry) => !seen.has(entry)).slice(0, Math.max(0, 8 - items.length))
      .forEach((entry) => items.push(relatedItem(`<b>${escapeHtml(entry)}</b>`, { ...reset, q: entry })));
    return `<section class="related"><h2>${escapeHtml(t('related'))}</h2><div class="related-grid">${items.join('')}</div></section>`;
  }

  /* ---------- rendering: knowledge panel ---------- */

  function factRow(label, valueHtml) {
    return `<div class="kp-fact"><dt>${escapeHtml(label)}:</dt> <dd>${valueHtml}</dd></div>`;
  }

  function factButton(text, patch) {
    return `<button type="button" data-apply="${escapeHtml(JSON.stringify(patch))}">${escapeHtml(text)}</button>`;
  }

  function renderFacts(book) {
    const id = Number(book.book_id);
    const author = firstAuthor(book.author);
    const language = languageCodes(book.language)[0];
    const year = Number(book.year) || 0;
    return [
      factRow(t('factAuthor'), author ? factButton(authorName(book.author), { author }) : escapeHtml(t('unknownAuthor'))),
      factRow(t('factYear'), year ? factButton(String(year), { year: String(year) }) : escapeHtml(t('unknownYear'))),
      factRow(t('factLanguage'), language ? factButton(languageName(book.language, true), { language }) : escapeHtml(languageName(''))),
      factRow(t('factId'), `<a href="${gutenbergUrl(id)}" target="_blank" rel="noopener">#${id}</a>`),
    ].join('');
  }

  function renderCarousel(book) {
    const others = (state.lastSearch?.response.body?.results || []).filter((other) => Number(other.book_id) !== Number(book.book_id)).slice(0, 6);
    if (!others.length) {
      return '';
    }
    const cards = others.map((other) => `<button type="button" data-select-id="${Number(other.book_id)}">` +
      `${miniCover(other)}<span class="kp-c-title">${escapeHtml(displayTitle(other.title))}</span></button>`).join('');
    return `<section class="kp-section"><h3>${escapeHtml(t('alsoInSearch'))}</h3><div class="kp-carousel">${cards}</div></section>`;
  }

  function renderKnowledgePanel(book) {
    const id = Number(book.book_id);
    const author = firstAuthor(book.author);
    const subtitle = author ? t('bookBy', { a: authorName(book.author) }) : t('book');
    const moreSection = author
      ? `<section class="kp-section" id="kp-more-section"><h3>${escapeHtml(t('moreByAuthor', { a: author }))}</h3>` +
        `<ul class="kp-list" id="kp-more"><li class="kp-muted">${escapeHtml(t('loading'))}</li></ul></section>`
      : '';
    return `<aside class="kp" aria-label="${escapeHtml(displayTitle(book.title))}">
      <div class="kp-hero"><div class="kp-cover">${fullCover(book)}</div></div>
      <div class="kp-body">
        <h2 class="kp-title">${escapeHtml(displayTitle(book.title))}</h2>
        <div class="kp-sub">${escapeHtml(subtitle)}</div>
        <div class="kp-actions">
          <a class="pill pill-primary" href="${readUrl(id)}" target="_blank" rel="noopener">${icon('book')}<span>${escapeHtml(t('readOnline'))}</span></a>
          <a class="pill" href="${textUrl(id)}" target="_blank" rel="noopener">${icon('download')}<span class="kp-pill-label">${escapeHtml(t('downloadText'))}</span></a>
        </div>
        <dl class="kp-facts" id="kp-facts">${renderFacts(book)}</dl>
        ${moreSection}
        ${renderCarousel(book)}
        <div class="kp-source" id="kp-source">${escapeHtml(t('loading'))}</div>
      </div>
    </aside>`;
  }

  async function selectBook(book, { reveal = false } = {}) {
    if (!book) {
      return;
    }
    state.selectedId = Number(book.book_id);
    els.side.innerHTML = renderKnowledgePanel(book);
    if (reveal && window.matchMedia('(max-width: 1000px)').matches) {
      els.side.scrollIntoView({ behavior: 'smooth', block: 'start' });
    }
    const sequence = ++state.panelSeq;
    state.panelController?.abort();
    const controller = new AbortController();
    state.panelController = controller;
    const author = firstAuthor(book.author);
    const moreParams = searchParams(state.query, { author, language: '', year: '', start: 0, limit: 6 });
    try {
      const [detail, more] = await Promise.all([
        state.api.book(book.book_id, controller.signal),
        author ? state.api.search(moreParams.toString(), controller.signal) : Promise.resolve(null),
      ]);
      if (sequence === state.panelSeq) {
        fillKnowledgePanel(book, detail, more);
      }
    } catch (error) {
      if (error.name !== 'AbortError') {
        throw error;
      }
    }
  }

  function fillKnowledgePanel(book, detail, more) {
    if (detail.ok && detail.body) {
      state.books.set(Number(detail.body.book_id), detail.body);
      els.side.querySelector('#kp-facts').innerHTML = renderFacts(detail.body);
    }
    fillMoreByAuthor(book, more);
    els.side.querySelector('#kp-source').innerHTML = renderSource(detail);
  }

  function fillMoreByAuthor(book, more) {
    const list = els.side.querySelector('#kp-more');
    if (!list) {
      return;
    }
    const others = (more?.ok ? more.body?.results || [] : []).filter((other) => Number(other.book_id) !== Number(book.book_id)).slice(0, 4);
    others.forEach((other) => state.books.set(Number(other.book_id), other));
    if (!others.length) {
      els.side.querySelector('#kp-more-section').remove();
      return;
    }
    list.innerHTML = others.length
      ? others.map((other) => `<li><button type="button" data-select-id="${Number(other.book_id)}">${miniCover(other)}` +
          `<span><span class="kp-li-title">${escapeHtml(displayTitle(other.title))}</span>` +
          `<span class="kp-li-meta">${escapeHtml([other.year || '', languageName(other.language, true)].filter(Boolean).join(' · '))}</span></span></button></li>`).join('')
      : `<li class="kp-muted">${escapeHtml(t('noMoreByAuthor'))}</li>`;
  }

  function renderSource(detail) {
    if (detail.status === 404) {
      return escapeHtml(t('bookGone'));
    }
    const parts = [t('sourceLine', {
      request: `<code>GET ${escapeHtml(detail.meta.path)}</code>`,
      status: detail.status || '—',
      ms: formatNumber(Math.round(detail.meta.elapsedMs || 0)),
    })];
    if (detail.meta.indexVersion) parts.push(escapeHtml(t('indexVersion', { v: detail.meta.indexVersion })));
    if (detail.meta.servedBy) parts.push(escapeHtml(t('servedBy', { node: detail.meta.servedBy })));
    if (detail.meta.demo) parts.push(escapeHtml(t('demoChip')));
    return parts.join(' · ');
  }

  /* ---------- tabs and tools ---------- */

  function renderTabs() {
    const languages = state.filters?.languages || [];
    const current = state.query.language;
    const tabs = PREFERRED_TAB_LANGUAGES.filter((code) => languages.includes(code));
    if (current && !tabs.includes(current)) {
      tabs.push(current);
    }
    const hasMore = languages.some((code) => !tabs.includes(code));
    const tab = (code, label, iconName = '') => `<button type="button" class="tab ${current === code ? 'is-active' : ''}" ` +
      `data-tab-language="${escapeHtml(code)}" ${current === code ? 'aria-current="page"' : ''}>${iconName ? icon(iconName) : ''}${escapeHtml(label)}</button>`;
    els.tabs.innerHTML = [
      tab('', t('tabAll'), 'search'),
      ...tabs.map((code) => tab(code, languageName(code, true))),
      hasMore ? `<button type="button" class="tab" data-action="more-languages" aria-haspopup="true" aria-expanded="false">${escapeHtml(t('tabMore'))}${icon('expand')}</button>` : '',
      '<span class="tabs-spacer"></span>',
      `<button type="button" class="tab" data-action="tools" aria-expanded="${state.toolsOpen || hasFilters(state.query)}">${escapeHtml(t('tools'))}</button>`,
    ].join('');
  }

  function renderTools() {
    const query = state.query;
    const open = state.toolsOpen || hasFilters(query);
    els.tools.hidden = !open;
    if (!open) {
      return;
    }
    const chip = (tool, isSet, label) => `<button type="button" class="tool-chip ${isSet ? 'is-set' : ''}" data-tool="${tool}" ` +
      `aria-haspopup="true" aria-expanded="false">${escapeHtml(label)}${icon('expand')}</button>`;
    els.tools.innerHTML = [
      chip('language', Boolean(query.language), query.language ? languageName(query.language, true) : t('anyLanguage')),
      chip('year', Boolean(query.year), query.year || t('anyYear')),
      chip('author', Boolean(query.author), query.author ? t('authorChip', { a: query.author }) : t('anyAuthor')),
      hasFilters(query) ? patchButton('tool-clear', '', t('clearFilters'), { author: '', language: '', year: '' }) : '',
    ].join('');
  }

  function menuOption(label, patch, isSelected) {
    return `<button type="button" class="menu-item ${isSelected ? 'is-selected' : ''}" data-apply="${escapeHtml(JSON.stringify(patch))}">${escapeHtml(label)}</button>`;
  }

  function languageMenu(trigger, codes) {
    const current = state.query.language;
    const options = codes
      .map((code) => ({ code, name: languageName(code, true) }))
      .sort((a, b) => a.name.localeCompare(b.name, locale()))
      .map(({ code, name }) => menuOption(name, { language: code }, current === code));
    openPopover(trigger, `<div class="menu-scroll">${menuOption(t('anyLanguage'), { language: '' }, !current)}${options.join('')}</div>`);
  }

  function yearMenu(trigger) {
    const current = state.query.year;
    const years = [...(state.filters?.years || [])].reverse();
    const form = `<form class="menu-input" data-filter-form="year"><input type="number" name="value" min="1" max="9999" ` +
      `placeholder="${escapeHtml(t('yearExact'))}" value="${escapeHtml(current)}"><button type="submit" class="btn-outline">${escapeHtml(t('apply'))}</button></form>`;
    const options = years.map((year) => menuOption(String(year), { year: String(year) }, current === String(year)));
    openPopover(trigger, `${form}<div class="menu-sep"></div><div class="menu-scroll">${menuOption(t('anyYear'), { year: '' }, !current)}${options.join('')}</div>`, {
      onOpen: (element) => element.querySelector('input').focus(),
    });
  }

  function authorMenu(trigger) {
    const current = state.query.author;
    const results = state.lastSearch?.response.body?.results || [];
    const authors = [...new Set(results.map((book) => firstAuthor(book.author)).filter(Boolean))].slice(0, 8);
    const form = `<form class="menu-input" data-filter-form="author"><input type="text" name="value" ` +
      `placeholder="${escapeHtml(t('authorContains'))}" value="${escapeHtml(current)}"><button type="submit" class="btn-outline">${escapeHtml(t('apply'))}</button></form>`;
    const options = authors.map((author) => menuOption(author, { author }, current === author));
    const suggestions = options.length ? `<div class="menu-title">${escapeHtml(t('authorsInResults'))}</div>${options.join('')}` : '';
    openPopover(trigger, `${form}<div class="menu-sep"></div>${menuOption(t('anyAuthor'), { author: '' }, !current)}${suggestions}`, {
      onOpen: (element) => element.querySelector('input').focus(),
    });
  }

  function openTool(trigger) {
    const tool = trigger.dataset.tool;
    if (tool === 'language') languageMenu(trigger, state.filters?.languages || []);
    if (tool === 'year') yearMenu(trigger);
    if (tool === 'author') authorMenu(trigger);
  }

  function openMoreLanguages(trigger) {
    const shown = new Set([...PREFERRED_TAB_LANGUAGES, state.query.language]);
    languageMenu(trigger, (state.filters?.languages || []).filter((code) => !shown.has(code)));
  }

  /* ---------- popovers ---------- */

  function openPopover(trigger, html, { align = 'left', className = '', onOpen } = {}) {
    if (popover?.trigger === trigger) {
      closePopover();
      return;
    }
    closePopover();
    hideSuggestions();
    const element = document.createElement('div');
    element.className = `popover ${className}`;
    element.innerHTML = html;
    document.body.append(element);
    const rect = trigger.getBoundingClientRect();
    const width = element.offsetWidth;
    const preferred = align === 'right' ? rect.right - width : rect.left;
    const left = Math.min(Math.max(8, preferred), window.innerWidth - width - 8);
    const below = rect.bottom + 6;
    const fitsBelow = below + element.offsetHeight < window.innerHeight - 8;
    element.style.position = 'fixed';
    element.style.left = `${left}px`;
    element.style.top = `${fitsBelow ? below : Math.max(8, rect.top - element.offsetHeight - 6)}px`;
    trigger.setAttribute('aria-expanded', 'true');
    popover = { element, trigger };
    onOpen?.(element);
  }

  function closePopover() {
    if (!popover) {
      return;
    }
    popover.element.remove();
    popover.trigger.setAttribute('aria-expanded', 'false');
    popover = null;
  }

  function openAppsMenu(trigger) {
    const tile = (iconName, label, attributes, colors) => `<${attributes.href ? 'a' : 'button type="button"'} class="app-tile" ` +
      `${Object.entries(attributes).map(([name, value]) => `${name}="${escapeHtml(value)}"`).join(' ')}>` +
      `<span class="app-icon" style="--a1:${colors[0]};--a2:${colors[1]}">${icon(iconName)}</span>${escapeHtml(label)}</${attributes.href ? 'a' : 'button'}>`;
    const external = { target: '_blank', rel: 'noopener' };
    openPopover(trigger, `<div class="apps-grid">
      ${tile('home', t('appHome'), { 'data-action': 'home' }, ['#5ef2ee', '#1e96f7'])}
      ${tile('code', t('appApi'), { href: apiDocsUrl(), ...external }, ['#1d283a', '#1e96f7'])}
      ${tile('book', t('appGutenberg'), { href: GUTENBERG, ...external }, ['#0fb3ad', '#134e4a'])}
      ${tile('cluster', t('appRepo'), { href: REPOSITORY, ...external }, ['#27235e', '#5b8def'])}
      ${tile('help', t('appHow'), { 'data-dialog': 'how-dialog' }, ['#22d3ee', '#0c4a6e'])}
      ${tile('settings', t('appSettings'), { 'data-dialog': 'settings-dialog' }, ['#38bdf8', '#1e3a8a'])}
    </div>`, { align: 'right' });
  }

  function openAccountMenu(trigger) {
    const team = TEAM.map((name) => `<li>${escapeHtml(name)}</li>`).join('');
    openPopover(trigger, `<div class="account-card">
      <div class="avatar" aria-hidden="true">bd</div>
      <div class="account-name">bigdata-devs</div>
      <div class="account-sub">${escapeHtml(t('accountSub'))}</div>
      <ul class="account-team">${team}</ul>
      <button type="button" class="btn-outline" data-dialog="about-dialog">${escapeHtml(t('about'))}</button>
    </div>`, { align: 'right' });
  }

  function openAdvancedSearch(trigger) {
    const query = document.body.classList.contains('view-results') ? state.query : emptyQuery();
    const languages = (state.filters?.languages || [])
      .map((code) => `<option value="${escapeHtml(code)}" ${query.language === code ? 'selected' : ''}>${escapeHtml(languageName(code, true))}</option>`).join('');
    const years = (state.filters?.years || []).map((year) => `<option value="${year}"></option>`).join('');
    openPopover(trigger, `<form class="advanced" data-advanced-form>
      <h3>${escapeHtml(t('advanced'))}</h3>
      <label>${escapeHtml(t('keywords'))}<input name="q" value="${escapeHtml(els.input.value)}" placeholder="sherlock holmes"></label>
      <label>${escapeHtml(t('author'))}<input name="author" value="${escapeHtml(query.author)}" placeholder="Arthur Conan Doyle"></label>
      <label>${escapeHtml(t('language'))}<select name="language"><option value="">${escapeHtml(t('anyLanguage'))}</option>${languages}</select></label>
      <label>${escapeHtml(t('year'))}<input name="year" type="number" min="1" max="9999" list="boogle-years" value="${escapeHtml(query.year)}" placeholder="${escapeHtml(t('anyYear'))}"><datalist id="boogle-years">${years}</datalist></label>
      <p class="advanced-hint" data-advanced-hint></p>
      <div class="advanced-actions">
        <button type="reset" class="btn-text">${escapeHtml(t('reset'))}</button>
        <button type="submit" class="btn-primary">${escapeHtml(t('searchLabel'))}</button>
      </div>
    </form>`, { align: 'right', onOpen: (element) => element.querySelector('input[name="q"]').focus() });
  }

  function submitAdvancedSearch(form) {
    const data = new FormData(form);
    const q = String(data.get('q') || '').trim();
    if (!q) {
      form.querySelector('[data-advanced-hint]').textContent = t('needKeywords');
      form.querySelector('input[name="q"]').focus();
      return;
    }
    navigate({
      q,
      author: String(data.get('author') || '').trim(),
      language: String(data.get('language') || ''),
      year: String(data.get('year') || '').trim(),
      start: 0,
    });
  }

  function openAboutResult(trigger) {
    const index = Number(trigger.dataset.about);
    const search = state.lastSearch;
    const book = search?.response.body?.results?.[index];
    if (!book) {
      return;
    }
    const position = state.query.start + index + 1;
    const total = formatNumber(Number(search.response.body.total) || 0);
    const path = `/search?${search.params.toString()}`;
    const curl = `curl -s "${apiBase()}${path}"`;
    openPopover(trigger, `<div class="about-result">
      <h3>${escapeHtml(t('aboutResult'))}</h3>
      <p>${escapeHtml(t('aboutResultSource'))}</p>
      <p>${escapeHtml(t('aboutResultPosition', { position, total }))}</p>
      <p>${escapeHtml(t('aboutResultId', { id: book.book_id }))}</p>
      <code>GET ${escapeHtml(path)}</code>
      <div class="advanced-actions">
        <a class="btn-text pill" href="${escapeHtml(`${apiBase()}/books/${Number(book.book_id)}`)}" target="_blank" rel="noopener">${escapeHtml(t('openJson'))}</a>
        <button type="button" class="btn-outline" data-action="copy" data-copy="${escapeHtml(curl)}">${escapeHtml(t('copyCurl'))}</button>
      </div>
    </div>`);
  }

  /* ---------- search box and suggestions ---------- */

  function updateSearchboxControls() {
    els.clear.hidden = !els.input.value;
    els.tune.classList.toggle('has-filters', document.body.classList.contains('view-results') && hasFilters(state.query));
  }

  function computeSuggestions(typed) {
    const value = typed.trim().toLowerCase();
    const history = readHistory();
    if (!value) {
      return history.length
        ? history.slice(0, MAX_SUGGESTIONS).map((text) => ({ kind: 'history', text }))
        : TRENDING.slice(0, MAX_SUGGESTIONS).map((text) => ({ kind: 'trending', text }));
    }
    const results = [];
    const seen = new Set([value]);
    const add = (kind, text) => {
      const key = text.toLowerCase();
      if (!seen.has(key) && results.length < MAX_SUGGESTIONS) {
        seen.add(key);
        results.push({ kind, text });
      }
    };
    history.filter((entry) => entry.toLowerCase().startsWith(value)).slice(0, 3).forEach((entry) => add('history', entry));
    VOCABULARY.filter((entry) => entry.startsWith(value)).forEach((entry) => add('word', entry));
    const words = value.split(/\s+/);
    const last = words.pop();
    const prefix = words.length ? `${words.join(' ')} ` : '';
    VOCABULARY_WORDS.filter((word) => word.startsWith(last) && word !== last).forEach((word) => add('word', prefix + word));
    VOCABULARY.filter((entry) => entry.includes(value)).forEach((entry) => add('word', entry));
    return results;
  }

  function boldCompletion(text, typed) {
    const value = typed.trim();
    if (value && text.toLowerCase().startsWith(value.toLowerCase())) {
      return `${escapeHtml(text.slice(0, value.length))}<b>${escapeHtml(text.slice(value.length))}</b>`;
    }
    return escapeHtml(text);
  }

  function suggestionIcon(kind) {
    return { history: 'history', trending: 'trending' }[kind] || 'search';
  }

  function renderSuggestions() {
    if (!suggest.items.length) {
      hideSuggestions();
      return;
    }
    const heading = !suggest.typed.trim() && suggest.items[0].kind === 'trending'
      ? `<li class="suggestions-title" role="presentation">${escapeHtml(t('trendingTitle'))}</li>` : '';
    els.suggestions.innerHTML = heading + suggest.items.map((item, index) => `<li class="suggestion ${item.kind === 'history' ? 'is-history' : ''} ` +
      `${index === suggest.active ? 'is-active' : ''}" role="option" id="suggestion-${index}" data-index="${index}" aria-selected="${index === suggest.active}">` +
      `${icon(suggestionIcon(item.kind))}<span class="s-text">${boldCompletion(item.text, suggest.typed)}</span>` +
      `${item.kind === 'history' ? `<button type="button" class="s-remove" data-remove="${index}" tabindex="-1">${escapeHtml(t('remove'))}</button>` : ''}</li>`).join('');
    els.suggestions.hidden = false;
    els.searchbox.classList.add('is-open');
    els.input.setAttribute('aria-expanded', 'true');
    if (suggest.active >= 0) {
      els.input.setAttribute('aria-activedescendant', `suggestion-${suggest.active}`);
    } else {
      els.input.removeAttribute('aria-activedescendant');
    }
  }

  function openSuggestions() {
    closePopover();
    suggest.typed = els.input.value;
    suggest.items = computeSuggestions(suggest.typed);
    suggest.active = -1;
    renderSuggestions();
  }

  function hideSuggestions() {
    if (!els.suggestions) {
      return;
    }
    els.suggestions.hidden = true;
    els.searchbox.classList.remove('is-open');
    els.input.setAttribute('aria-expanded', 'false');
    els.input.removeAttribute('aria-activedescendant');
    suggest.active = -1;
  }

  function moveSuggestion(step) {
    const count = suggest.items.length;
    if (!count) {
      return;
    }
    let next = suggest.active + step;
    if (next >= count) next = -1;
    if (next < -1) next = count - 1;
    suggest.active = next;
    els.input.value = next >= 0 ? suggest.items[next].text : suggest.typed;
    updateSearchboxControls();
    renderSuggestions();
  }

  function onInputKeydown(event) {
    if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
      event.preventDefault();
      if (els.suggestions.hidden) {
        openSuggestions();
        return;
      }
      moveSuggestion(event.key === 'ArrowDown' ? 1 : -1);
    } else if (event.key === 'Escape' && !els.suggestions.hidden) {
      event.preventDefault();
      els.input.value = suggest.typed;
      updateSearchboxControls();
      hideSuggestions();
    }
  }

  function onSuggestionClick(event) {
    const removeButton = event.target.closest('[data-remove]');
    if (removeButton) {
      removeFromHistory(suggest.items[Number(removeButton.dataset.remove)].text);
      openSuggestions();
      els.input.focus();
      return;
    }
    const item = event.target.closest('.suggestion');
    if (item) {
      submitQuery(suggest.items[Number(item.dataset.index)].text);
    }
  }

  function wireSearchbox() {
    els.searchbox.addEventListener('submit', (event) => {
      event.preventDefault();
      submitQuery(els.input.value);
    });
    els.input.addEventListener('input', () => {
      updateSearchboxControls();
      openSuggestions();
    });
    els.input.addEventListener('mousedown', () => {
      if (els.suggestions.hidden) {
        requestAnimationFrame(openSuggestions);
      }
    });
    els.input.addEventListener('keydown', onInputKeydown);
    els.searchbox.addEventListener('focusout', (event) => {
      if (!els.searchbox.contains(event.relatedTarget)) {
        hideSuggestions();
      }
    });
    els.suggestions.addEventListener('pointerdown', (event) => event.preventDefault());
    els.suggestions.addEventListener('click', onSuggestionClick);
    els.clear.addEventListener('click', () => {
      els.input.value = '';
      updateSearchboxControls();
      els.input.focus();
      openSuggestions();
    });
    els.tune.addEventListener('click', () => openAdvancedSearch(els.tune));
    els.searchButton.addEventListener('click', () => submitQuery(els.input.value, { keepFilters: false }));
  }

  /* ---------- feeling lucky ---------- */

  function moodLabel(index) {
    return t(`mood_${MOODS[index].id}`);
  }

  function renderLuckyLabel() {
    els.luckyReel.classList.remove('is-rolling');
    els.luckyReel.innerHTML = `<span>${escapeHtml(moodLabel(lucky.index))}</span>`;
  }

  function rollLucky(nextIndex) {
    clearTimeout(lucky.timer);
    els.luckyReel.innerHTML = `<span>${escapeHtml(moodLabel(lucky.index))}</span><span>${escapeHtml(moodLabel(nextIndex))}</span>`;
    void els.luckyReel.offsetWidth;
    els.luckyReel.classList.add('is-rolling');
    lucky.index = nextIndex;
    lucky.timer = setTimeout(renderLuckyLabel, 300);
  }

  function spinLucky() {
    let next = lucky.index;
    while (next === lucky.index) {
      next = Math.floor(Math.random() * MOODS.length);
    }
    rollLucky(next);
  }

  async function feelLucky() {
    const q = els.input.value.trim();
    if (!q) {
      navigate({ q: randomItem(TRENDING) });
      return;
    }
    progressStart();
    const response = await state.api.search(new URLSearchParams({ q, limit: '1' }).toString()).catch(() => null);
    progressDone();
    const top = response?.ok ? response.body?.results?.[0] : null;
    if (top) {
      addToHistory(q);
      window.location.href = gutenbergUrl(Number(top.book_id));
    } else {
      navigate({ q });
    }
  }

  function wireLuckyButton() {
    els.lucky.addEventListener('mouseenter', spinLucky);
    els.lucky.addEventListener('mouseleave', () => {
      if (lucky.index !== 0) {
        rollLucky(0);
      }
    });
    els.lucky.addEventListener('click', () => {
      const mood = MOODS[lucky.index];
      if (mood.id === 'lucky') {
        feelLucky();
      } else {
        navigate({ q: mood.query || randomItem(TRENDING) });
      }
    });
  }

  /* ---------- theme, language, links ---------- */

  function isDarkTheme() {
    return settings.theme === 'dark' || (settings.theme === 'auto' && window.matchMedia('(prefers-color-scheme: dark)').matches);
  }

  function applyTheme() {
    const dark = isDarkTheme();
    document.documentElement.dataset.theme = dark ? 'dark' : 'light';
    els.themeToggle.querySelector('use').setAttribute('href', dark ? '#i-light' : '#i-dark');
  }

  function toggleTheme() {
    settings.theme = isDarkTheme() ? 'light' : 'dark';
    saveSettings();
    applyTheme();
  }

  function renderOfferedIn() {
    const other = settings.language === 'es' ? ['en', 'English'] : ['es', 'Español'];
    els.offeredIn.innerHTML = `${escapeHtml(t('offeredIn'))} <button type="button" data-action="language" data-language="${other[0]}">${other[1]}</button>`;
  }

  function applyTranslations() {
    document.documentElement.lang = settings.language;
    document.querySelectorAll('[data-i18n]').forEach((element) => {
      element.textContent = t(element.dataset.i18n);
    });
    document.querySelectorAll('[data-i18n-html]').forEach((element) => {
      element.innerHTML = t(element.dataset.i18nHtml);
    });
    document.querySelectorAll('[data-i18n-attr]').forEach((element) => {
      element.dataset.i18nAttr.split(',').forEach((pair) => {
        const [attribute, key] = pair.split(':');
        element.setAttribute(attribute, t(key));
      });
    });
    els.teamList.innerHTML = TEAM.map((name) => `<li>${escapeHtml(name)}</li>`).join('');
    renderLuckyLabel();
    renderOfferedIn();
  }

  function updateLinks() {
    els.footerApiLink.href = apiDocsUrl();
    els.footerRepoLink.href = REPOSITORY;
    els.aboutRepoLink.href = REPOSITORY;
  }

  function switchLanguage(language) {
    settings.language = language;
    saveSettings();
    applyTranslations();
    setClusterStatus(els.clusterStatus.className.replace(/.*is-(\w+).*/, '$1'));
    route();
  }

  /* ---------- dialogs and settings ---------- */

  function openDialog(id) {
    closePopover();
    const dialog = document.getElementById(id);
    if (id === 'settings-dialog') {
      fillSettingsForm();
    }
    if (typeof dialog.showModal === 'function') {
      dialog.showModal();
    } else {
      dialog.setAttribute('open', '');
    }
  }

  function fillSettingsForm() {
    const form = els.settingsForm;
    form.elements.apiBase.value = settings.apiBase;
    form.elements.apiBase.placeholder = defaultApiBase();
    form.elements.pageSize.value = String(settings.pageSize);
    form.elements.theme.value = settings.theme;
    form.elements.language.value = settings.language;
    form.elements.demo.checked = isDemo();
    const status = document.getElementById('setting-api-status');
    status.className = 'field-hint';
    status.textContent = t('apiUrlHint');
  }

  async function saveSettingsForm(event) {
    event.preventDefault();
    const form = els.settingsForm;
    const previousLanguage = settings.language;
    settings = {
      ...settings,
      apiBase: form.elements.apiBase.value.trim().replace(/\/+$/, ''),
      pageSize: Number(form.elements.pageSize.value) || 10,
      theme: form.elements.theme.value || 'auto',
      language: form.elements.language.value || 'es',
      demo: form.elements.demo.checked,
    };
    urlFlags.demo = null;
    saveSettings();
    document.getElementById('settings-dialog').close();
    applyTheme();
    if (settings.language !== previousLanguage) {
      applyTranslations();
    }
    await rebuildApi();
    navigate({ ...state.query, start: 0 }, { replace: true });
    showToast(t('settingsSaved'));
  }

  async function testConnection() {
    const status = document.getElementById('setting-api-status');
    const base = els.settingsForm.elements.apiBase.value.trim() || defaultApiBase();
    status.className = 'field-hint';
    status.textContent = t('testing');
    const response = await createHttpApi(base).filters();
    if (response.ok && response.body) {
      const filters = normalizeFilters(response.body);
      status.className = 'field-hint is-ok';
      status.textContent = t('testOk', { languages: filters.languages.length, years: filters.years.length });
    } else {
      status.className = 'field-hint is-error';
      status.textContent = t('testFail', { detail: response.status ? `HTTP ${response.status}` : base });
    }
  }

  function leaveDemo() {
    urlFlags.demo = null;
    settings.demo = false;
    saveSettings();
    rebuildApi().then(() => navigate({ ...state.query }, { replace: true }));
  }

  function enterDemo() {
    urlFlags.demo = true;
    rebuildApi().then(() => navigate({ ...state.query }, { replace: true }));
  }

  function wireDialogs() {
    document.querySelectorAll('dialog').forEach((dialog) => {
      dialog.addEventListener('click', (event) => {
        if (event.target === dialog || event.target.closest('[data-close]')) {
          dialog.close();
        }
      });
    });
    els.settingsForm.addEventListener('submit', saveSettingsForm);
    document.getElementById('setting-test').addEventListener('click', testConnection);
    document.getElementById('setting-clear-history').addEventListener('click', () => {
      writeStore(HISTORY_KEY, []);
      showToast(t('historyCleared'));
    });
  }

  /* ---------- feedback ---------- */

  function progressStart() {
    els.progress.className = 'progress';
    void els.progress.offsetWidth;
    els.progress.className = 'progress is-running';
  }

  function progressDone() {
    els.progress.className = 'progress is-done';
  }

  function showToast(text) {
    const toast = document.createElement('div');
    toast.className = 'toast';
    toast.setAttribute('role', 'status');
    toast.textContent = text;
    document.body.append(toast);
    setTimeout(() => toast.remove(), 2400);
  }

  async function copyText(text) {
    try {
      await navigator.clipboard.writeText(text);
    } catch (error) {
      const area = document.createElement('textarea');
      area.value = text;
      document.body.append(area);
      area.select();
      document.execCommand('copy');
      area.remove();
    }
    showToast(t('copied'));
  }

  /* ---------- global events ---------- */

  function handleAction(target) {
    const action = target.dataset.action;
    const actions = {
      retry: retrySearch,
      settings: () => openDialog('settings-dialog'),
      demo: enterDemo,
      focus: () => els.input.select(),
      home: () => navigate(emptyQuery()),
      tools: () => {
        state.toolsOpen = !(state.toolsOpen || hasFilters(state.query));
        renderTabs();
        renderTools();
      },
      'more-languages': () => openMoreLanguages(target),
      language: () => switchLanguage(target.dataset.language),
      copy: () => copyText(target.dataset.copy),
    };
    actions[action]?.();
  }

  function isPlainClick(event) {
    return event.button === 0 && !event.metaKey && !event.ctrlKey && !event.shiftKey && !event.altKey;
  }

  function onDocumentClick(event) {
    const target = event.target.closest('[data-apply],[data-action],[data-dialog],[data-select-id],[data-page],[data-book],[data-about],[data-tab-language],[data-tool]');
    if (!target) {
      return;
    }
    if (target.matches('[data-book]')) {
      if (!isPlainClick(event)) return;
      event.preventDefault();
      selectBook(state.books.get(Number(target.dataset.book)), { reveal: true });
    } else if (target.matches('[data-page]')) {
      if (!isPlainClick(event)) return;
      event.preventDefault();
      navigate({ ...state.query, start: (Number(target.dataset.page) - 1) * settings.pageSize });
    } else if (target.matches('[data-apply]')) {
      closePopover();
      applyPatch(JSON.parse(target.dataset.apply));
    } else if (target.matches('[data-select-id]')) {
      selectBook(state.books.get(Number(target.dataset.selectId)), { reveal: true });
    } else if (target.matches('[data-tab-language]')) {
      applyPatch({ language: target.dataset.tabLanguage });
    } else if (target.matches('[data-tool]')) {
      openTool(target);
    } else if (target.matches('[data-about]')) {
      openAboutResult(target);
    } else if (target.matches('[data-dialog]')) {
      openDialog(target.dataset.dialog);
    } else {
      handleAction(target);
    }
  }

  function onDocumentSubmit(event) {
    const form = event.target;
    if (form.matches('[data-advanced-form]')) {
      event.preventDefault();
      submitAdvancedSearch(form);
    } else if (form.matches('[data-filter-form]')) {
      event.preventDefault();
      closePopover();
      applyPatch({ [form.dataset.filterForm]: String(new FormData(form).get('value') || '').trim() });
    }
  }

  function onDocumentKeydown(event) {
    const typing = event.target.closest('input, textarea, select, [contenteditable="true"]');
    if (event.key === '/' && !typing && !document.querySelector('dialog[open]')) {
      event.preventDefault();
      els.input.focus();
      els.input.select();
    } else if (event.key === 'Escape' && popover) {
      const trigger = popover.trigger;
      closePopover();
      trigger.focus();
    }
  }

  function wireGlobalEvents() {
    document.addEventListener('click', onDocumentClick);
    document.addEventListener('submit', onDocumentSubmit);
    document.addEventListener('keydown', onDocumentKeydown);
    document.addEventListener('load', onCoverLoaded, true);
    document.addEventListener('error', onCoverFailed, true);
    document.addEventListener('pointerdown', (event) => {
      if (popover && !popover.element.contains(event.target) && !popover.trigger.contains(event.target)) {
        closePopover();
      }
    });
    window.addEventListener('scroll', () => {
      els.topbar.classList.toggle('is-scrolled', window.scrollY > 4);
      closePopover();
    }, { passive: true });
    window.addEventListener('resize', closePopover);
    window.addEventListener('popstate', route);
    window.matchMedia('(prefers-color-scheme: dark)').addEventListener('change', () => {
      if (settings.theme === 'auto') applyTheme();
    });
    els.themeToggle.addEventListener('click', toggleTheme);
    els.appsButton.addEventListener('click', () => openAppsMenu(els.appsButton));
    els.accountButton.addEventListener('click', () => openAccountMenu(els.accountButton));
    els.demoExit.addEventListener('click', leaveDemo);
    els.topbarLogo.addEventListener('click', (event) => {
      if (isPlainClick(event)) {
        event.preventDefault();
        navigate(emptyQuery());
      }
    });
  }

  function cacheElements() {
    const byId = (id) => document.getElementById(id);
    Object.assign(els, {
      topbar: byId('topbar'),
      topbarLogo: byId('topbar-logo'),
      topbarSearch: byId('topbar-search'),
      home: byId('home'),
      homeSearchSlot: byId('home-search-slot'),
      searchbox: byId('searchbox'),
      input: byId('search-input'),
      clear: byId('search-clear'),
      tune: byId('search-tune'),
      suggestions: byId('suggestions'),
      searchButton: byId('search-button'),
      lucky: byId('lucky-button'),
      luckyReel: byId('lucky-reel'),
      offeredIn: byId('offered-in'),
      serp: byId('serp'),
      tabs: byId('tabs'),
      tools: byId('tools'),
      main: byId('serp-main'),
      side: byId('serp-side'),
      progress: byId('progress'),
      demoBanner: byId('demo-banner'),
      demoExit: byId('demo-exit'),
      themeToggle: byId('theme-toggle'),
      appsButton: byId('apps-button'),
      accountButton: byId('account-button'),
      clusterStatus: byId('cluster-status'),
      footerApiLink: byId('footer-api-link'),
      footerRepoLink: byId('footer-repo-link'),
      aboutRepoLink: byId('about-repo-link'),
      teamList: byId('team-list'),
      settingsForm: byId('settings-form'),
    });
  }

  async function init() {
    cacheElements();
    consumeUrlFlags();
    applyTheme();
    applyTranslations();
    wireSearchbox();
    wireLuckyButton();
    wireDialogs();
    wireGlobalEvents();
    await rebuildApi();
    route();
  }

  init();
})();
