// Ambient declaration for global CSS side-effect imports (e.g.
// `import "./globals.css"`). Next ships types for CSS Modules (*.module.css)
// but not plain global stylesheets, so declare them here to satisfy the editor
// under strict TypeScript. CSS Module imports still use Next's more specific
// *.module.css declaration.
declare module "*.css";
