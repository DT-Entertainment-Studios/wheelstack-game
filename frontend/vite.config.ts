import adapter from "@sveltejs/adapter-static";
import { sveltekit } from "@sveltejs/kit/vite";
import { defineConfig, loadEnv } from "vite";

export default defineConfig(({ mode }) => {
    const env = loadEnv(mode, false, ["BUILDER_OUTPUT_DIR"]);
    const buildDir = env.BUILDER_OUTPUT_DIR;
    return {
        plugins: [
            sveltekit({
                adapter: adapter({
                    fallback: "index.html",
                    ...(buildDir ? { pages: buildDir, assets: buildDir } : {}),
                }),
            }),
        ],
    };
});
