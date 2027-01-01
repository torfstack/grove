<script lang="ts">
  const id = $props.id();
</script>

<svg class="landscape" aria-hidden="true" preserveAspectRatio="xMaxYMax slice" viewBox="0 0 310 182">
  <defs>
    <path id="{id}-pine" d="M0 0 -12 29 -6 27 -17 49 -9 46 -21 71 -2 68 -2 83 2 83 2 68 21 71 9 46 17 49 6 27 12 29Z"/>
    <path id="{id}-fir" d="M0 0 -14 48 -8 46 -21 88 -2 85 -2 101 2 101 2 85 21 88 8 46 14 48Z"/>
  </defs>
  <circle class="sun" cx="185" cy="61" r="32" fill="#ffce72"/>
  <path class="cloud" d="M86 46h72m-43-6h28m67 28h68m-53-5h23" stroke="#fff" stroke-width="3" stroke-linecap="round" opacity=".8"/>
  <path fill="#accfc1" d="M0 157 125 71 169 99 259 48 310 89V182H0Z"/>
  <path fill="#7cb69d" d="M0 165 82 112 134 125 220 92 310 139V182H0Z"/>
  <g fill="#4a9479">
    <path d="M0 182Q85 129 156 131T310 74V182Z"/>
    <use href="#{id}-fir" transform="translate(178 88) scale(.5)"/>
    <use href="#{id}-pine" transform="translate(194 86) scale(.6)"/>
    <use href="#{id}-pine" transform="translate(229 63) scale(.7)"/>
    <use href="#{id}-fir" transform="translate(252 60) scale(.65)"/>
  </g>
  <path d="M45 181Q102 149 199 138T310 117V182Z" fill="#e1edce"/>
  <path d="M40 185Q183 120 310 160V185Z" fill="#26745a"/>
  <g fill="#134f40">
    <path d="M100 185Q194 164 310 106V185Z"/>
    <use href="#{id}-pine" transform="translate(147 113) scale(.78)"/>
    <use href="#{id}-fir" transform="translate(169 81) scale(.93)"/>
    <use href="#{id}-pine" transform="translate(209 98) scale(.86)"/>
    <use href="#{id}-fir" transform="translate(265 8) scale(1.46)"/>
    <use href="#{id}-pine" transform="translate(299 35) scale(1.3)"/>
    <use href="#{id}-pine" transform="translate(239 62) scale(1.18)"/>
  </g>
  <path class="birds" d="M74 67q5-2 9 2 2-6 8-7m8-6q4 0 7 3 2-5 7-5" fill="none" stroke="#18634e" stroke-width="2" stroke-linecap="round"/>
  <path class="trail" d="M44 181Q102 149 199 138T310 117" fill="none" stroke="#fff9ac" stroke-width="4" stroke-linecap="round" stroke-dasharray="30 275"/>
</svg>
