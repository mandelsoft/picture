package org.mandelsoft.picture.ide.pic;

import java.io.BufferedReader;
import java.io.InputStream;
import java.io.InputStreamReader;
import java.nio.charset.StandardCharsets;
import java.util.Collections;
import java.util.HashMap;
import java.util.HashSet;
import java.util.Map;
import java.util.Set;

/**
 * The words of the PIC format (keywords, built-in element types and
 * attributes), generated from the Go code by go generate into the resource
 * picture-pic/words.txt.
 */
final class PicWords {
    private static final Map<String, Set<String>> WORDS = load();

    private PicWords() {
    }

    static boolean is(String section, String word) {
        return WORDS.getOrDefault(section, Collections.emptySet()).contains(word);
    }

    private static Map<String, Set<String>> load() {
        Map<String, Set<String>> res = new HashMap<>();
        try (InputStream in = PicWords.class.getResourceAsStream("/picture-pic/words.txt")) {
            if (in == null) {
                return res;
            }
            BufferedReader r = new BufferedReader(new InputStreamReader(in, StandardCharsets.UTF_8));
            for (String l; (l = r.readLine()) != null; ) {
                int c = l.indexOf(':');
                if (l.startsWith("#") || c < 0) {
                    continue;
                }
                Set<String> s = new HashSet<>();
                for (String w : l.substring(c + 1).trim().split("\\s+")) {
                    if (!w.isEmpty()) {
                        s.add(w);
                    }
                }
                res.put(l.substring(0, c).trim(), s);
            }
        } catch (Exception e) {
            // no highlighting of words
        }
        return res;
    }
}
