<template>
  <div class="home-light-field" aria-hidden="true" />
</template>

<style scoped>
/* Steep Warm-Paper canvas: calm background without ambient gradient blobs. */
.home-light-field { position: absolute; inset: 0; pointer-events: none; }
.home-light-field::before { position: absolute; inset: 0; content: ''; background-image: none; }
</style>
