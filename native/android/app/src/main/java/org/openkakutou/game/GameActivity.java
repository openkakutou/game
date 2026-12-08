package org.openkakutou.game;

import java.io.File;
import java.util.ArrayList;
import java.util.List;

import org.libsdl.app.SDLActivity;

/**
 * Starts the Go game (libmain.so, its exported SDL_main) through SDL's
 * activity, as Ikemen GO's Android build does.
 *
 * The game folder is the app's own external files folder
 * (Android/data/org.openkakutou.game/files), passed as -content: it needs no
 * permission and is filled over USB. Picking another folder is backlog item
 * 048. An "args" string extra adds command-line arguments (e.g. a quick
 * versus: "kfm kfm -s stage0"), as the desktop command line takes them; an
 * explicit -content among them replaces the default folder.
 */
public class GameActivity extends SDLActivity {
    @Override
    protected String[] getLibraries() {
        return new String[] {"SDL2", "SDL2_mixer", "main"};
    }

    @Override
    protected String[] getArguments() {
        List<String> args = new ArrayList<>();
        String extra = getIntent().getStringExtra("args");
        if (extra != null) {
            for (String arg : extra.trim().split("\\s+")) {
                if (!arg.isEmpty()) {
                    args.add(arg);
                }
            }
        }
        // After the extra arguments: characters come before any option
        // (Ikemen GO's command line), and an explicit -content wins.
        if (args.contains("-content")) {
            return args.toArray(new String[0]);
        }
        args.add("-content");
        args.add(gameFolder().getAbsolutePath());
        return args.toArray(new String[0]);
    }

    /** The external files folder, or the internal one when no external storage is mounted. */
    private File gameFolder() {
        File external = getExternalFilesDir(null);
        if (external != null) {
            return external;
        }
        return getFilesDir();
    }
}
