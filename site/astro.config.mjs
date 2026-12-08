import { defineConfig } from "astro/config";
import starlight from "@astrojs/starlight";

export default defineConfig({
  site: "https://seyalco.github.io",
  base: "/ConTeXt-Studio",
  integrations: [
    starlight({
      title: "ConTeXt Studio",
      description:
        "A turnkey publishing studio, template designer, CLI, and MCP server for deterministic ConTeXt LMTX typesetting.",
      logo: {
        src: "./src/assets/logo.svg",
      },
      favicon: "/favicon.svg",
      social: [
        {
          icon: "github",
          label: "GitHub",
          href: "https://github.com/seyalco/ConTeXt-Studio",
        },
      ],
      customCss: ["./src/styles/custom.css"],
      sidebar: [
        {
          label: "Getting Started",
          items: [
            { label: "Installation & Setup", slug: "getting-started/installation" },
            { label: "First 5 Minutes Tour", slug: "getting-started/quickstart" },
          ],
        },
        {
          label: "Studio Guide",
          items: [
            {
              label: "Writing Desk & Templates",
              slug: "studio/writing-and-templates",
            },
            {
              label: "Compile Tags & Multilingual RTL",
              slug: "studio/tags-and-multilingual",
            },
            {
              label: "S3 Sync & git alp Assets",
              slug: "studio/assets-and-alp",
            },
          ],
        },
        {
          label: "AI, CLI & Automation",
          items: [
            { label: "CLI & MCP Server", slug: "automation/cli-and-mcp" },
          ],
        },
        {
          label: "Self-Hosting & Architecture",
          items: [
            {
              label: "Deployment, Security & Licensing",
              slug: "deployment/self-hosting-and-security",
            },
          ],
        },
      ],
    }),
  ],
});
