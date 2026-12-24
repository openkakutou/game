// The version of this package, as the release tags it: read from package.json, never written out here.
import packageJson from "../package.json" with { type: "json" };

export const appVersion: string = packageJson.version;
