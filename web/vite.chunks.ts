// Vendor chunk groups shared by the web and desktop builds.
//
// Routes are already lazily imported, so these groups do not reduce the initial
// payload; they keep the vendor code in stable, separately cached files so an
// application change does not invalidate ~1 MB of third-party code.
//
// Rolldown resolves `output.codeSplitting` first and ignores `manualChunks` /
// `advancedChunks` when both are present, so only `codeSplitting` is used here.
export const vendorChunks = {
  groups: [
    // Highest priority so Vue itself is never swallowed by a library group.
    { name: 'framework', test: /[\\/]node_modules[\\/](@vue[\\/]|vue[\\/]|vue-router[\\/])/, priority: 5 },
    { name: 'element-plus', test: /[\\/]node_modules[\\/]element-plus[\\/]/, priority: 4 },
    { name: 'markdown', test: /[\\/]node_modules[\\/](marked|dompurify)[\\/]/, priority: 4 },
    { name: 'drag', test: /[\\/]node_modules[\\/]vue-draggable-plus[\\/]/, priority: 4 },
  ],
}
