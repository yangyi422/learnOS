<template>
  <div class="bgfx" aria-hidden="true">
    <span class="bgfx__ambient"></span>
    <span class="bgfx__grid"></span>
    <svg class="bgfx__svg" viewBox="0 0 1440 900" preserveAspectRatio="xMidYMid slice">
      <g class="bgfx__g bgfx__circuit">
        <path class="bgfx__trace" d="M-20 180H260L320 240H620L680 180H1100L1160 240H1460" />
        <path class="bgfx__trace" d="M-20 640H180L240 700H520L580 760H980L1040 700H1460" />
        <path class="bgfx__trace" d="M560 -20V140L620 200V420" />
        <path class="bgfx__trace" d="M760 480V640L820 700V920" />
        <path class="bgfx__trace" d="M1300 -20V300L1240 360V660" />
        <path class="bgfx__trace bgfx__trace--2" d="M1460 430H1180L1120 490H860L800 430H660" />
        <path class="bgfx__trace bgfx__trace--2" d="M-20 830H140L200 770H430" />
        <path class="bgfx__live" d="M1460 430H1180L1120 490H860L800 430H660" />
        <path class="bgfx__live bgfx__live--b" d="M-20 830H140L200 770H430" />
        <path class="bgfx__live bgfx__live--c" d="M560 -20V140L620 200V420" />
        <circle class="bgfx__via" cx="660" cy="430" r="5" />
        <circle class="bgfx__via" cx="620" cy="420" r="5" />
        <circle class="bgfx__via" cx="820" cy="700" r="5" />
        <circle class="bgfx__via" cx="1240" cy="660" r="5" />
        <circle class="bgfx__via" cx="430" cy="770" r="5" />
        <circle class="bgfx__pad" cx="260" cy="180" r="2.5" />
        <circle class="bgfx__pad" cx="1100" cy="180" r="2.5" />
        <circle class="bgfx__pad" cx="180" cy="640" r="2.5" />
        <circle class="bgfx__pad" cx="980" cy="760" r="2.5" />
        <circle class="bgfx__pad" cx="1240" cy="360" r="2.5" />
      </g>
      <g class="bgfx__g bgfx__hud">
        <circle class="bgfx__arc bgfx__arc--1" cx="720" cy="450" r="280" />
        <circle class="bgfx__arc bgfx__arc--2" cx="720" cy="450" r="400" />
        <path class="bgfx__axis" d="M0 450H620M820 450H1440M720 0V330M720 570V900" />
        <path class="bgfx__tick" d="M600 444V456M840 444V456M714 310H726M714 590H726" />
      </g>
    </svg>
    <span class="bgfx__vol"></span>
    <span class="bgfx__scan"></span>
    <span class="bgfx__blob bgfx__blob--1"></span>
    <span class="bgfx__blob bgfx__blob--2"></span>
    <span class="bgfx__blob bgfx__blob--3"></span>
    <span class="bgfx__blob bgfx__blob--4"></span>
    <span class="bgfx__blob bgfx__blob--5"></span>
    <span class="bgfx__blob bgfx__blob--6"></span>
  </div>
</template>
