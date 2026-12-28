package org.mandelsoft.picture.ide;

import com.google.gson.Gson;
import com.google.gson.JsonArray;
import com.google.gson.JsonElement;
import com.google.gson.JsonObject;
import com.intellij.lang.documentation.AbstractDocumentationProvider;
import com.intellij.openapi.editor.Editor;
import com.intellij.openapi.vfs.VirtualFile;
import com.intellij.psi.PsiElement;
import com.intellij.psi.PsiFile;
import org.jetbrains.annotations.NotNull;
import org.jetbrains.annotations.Nullable;

import java.io.InputStream;
import java.io.InputStreamReader;
import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.List;

/**
 * The documentation of the words of picture descriptions (Ctrl+Q and on
 * hover): element types, fields, functions and values, taken from the help
 * index of the renderer (package help, the resource picture-help/help.json
 * written by make web), like the help of the editor in the browser.
 */
public final class PictureDocumentationProvider extends AbstractDocumentationProvider {
    private static volatile JsonObject index;

    private static JsonObject index() {
        if (index == null) {
            synchronized (PictureDocumentationProvider.class) {
                if (index == null) {
                    JsonObject res = new JsonObject();
                    try (InputStream in = PictureDocumentationProvider.class.getResourceAsStream("/picture-help/help.json")) {
                        if (in != null) {
                            res = new Gson().fromJson(new InputStreamReader(in, StandardCharsets.UTF_8), JsonObject.class);
                        }
                    } catch (Exception ignored) {
                    }
                    index = res;
                }
            }
        }
        return index;
    }

    private static boolean described(@Nullable PsiElement e) {
        if (e == null) {
            return false;
        }
        PsiFile f = e.getContainingFile();
        if (f == null) {
            return false;
        }
        VirtualFile v = f.getOriginalFile().getVirtualFile();
        return v != null && Descriptions.is(v);
    }

    @Override
    public @Nullable PsiElement getCustomDocumentationElement(@NotNull Editor editor, @NotNull PsiFile file,
                                                              @Nullable PsiElement contextElement, int targetOffset) {
        if (contextElement == null || !described(contextElement)) {
            return null;
        }
        return word(contextElement, targetOffset).isEmpty() ? null : contextElement;
    }

    @Override
    public @Nullable String generateDoc(PsiElement element, @Nullable PsiElement originalElement) {
        PsiElement e = originalElement != null ? originalElement : element;
        if (!described(e)) {
            return null;
        }
        String w = word(e, -1);
        if (w.isEmpty()) {
            return null;
        }
        return doc(w, context(e));
    }

    @Override
    public @Nullable String generateHoverDoc(@NotNull PsiElement element, @Nullable PsiElement originalElement) {
        return generateDoc(element, originalElement);
    }

    /** word returns the word of the element (names may contain : and -). */
    private static String word(PsiElement e, int offset) {
        String t = e.getText();
        if (t == null) {
            return "";
        }
        t = t.trim();
        if (t.length() >= 2 && (t.startsWith("\"") && t.endsWith("\"") || t.startsWith("'") && t.endsWith("'"))) {
            t = t.substring(1, t.length() - 1);
        }
        if (!t.matches("[A-Za-z_@~][A-Za-z0-9_:.\\-]*")) {
            return "";
        }
        // a path of names (a.b.ne): the last part
        int dot = t.lastIndexOf('.');
        if (dot >= 0 && dot < t.length() - 1) {
            t = t.substring(dot + 1);
        }
        while (t.endsWith(":")) {
            t = t.substring(0, t.length() - 1);
        }
        return t;
    }

    /** context tells whether the word is a key (field), the value of type or else. */
    private static String context(PsiElement e) {
        String own = e.getText() == null ? "" : e.getText().trim();
        if (own.endsWith(":")) {
            return "field";
        }
        return context(e.getContainingFile().getText(), e.getTextRange().getStartOffset(), e.getTextRange().getEndOffset());
    }

    /** helpAt returns the documentation of the word at an offset of a text as HTML, null if none. */
    static @Nullable String helpAt(String text, int offset) {
        int s = Math.min(Math.max(offset, 0), text.length()), e = s;
        while (s > 0 && isWord(text.charAt(s - 1))) {
            s--;
        }
        while (e < text.length() && isWord(text.charAt(e))) {
            e++;
        }
        if (s == e) {
            return null;
        }
        String w = text.substring(s, e);
        int dot = w.lastIndexOf('.');
        if (dot >= 0 && dot < w.length() - 1) {
            w = w.substring(dot + 1);
        }
        while (w.endsWith(":")) {
            w = w.substring(0, w.length() - 1);
        }
        if (!w.matches("[A-Za-z_@~][A-Za-z0-9_:\\-]*")) {
            return null;
        }
        // a key written as name: (the colon belongs to the YAML key)
        String ctx = text.substring(s, e).endsWith(":") ? "field" : context(text, s, e);
        return doc(w, ctx);
    }

    /** wordOf returns the word at an offset of a text (names, paths, qualified names). */
    static String wordOf(String text, int offset) {
        int s = Math.min(Math.max(offset, 0), text.length()), e = s;
        while (s > 0 && isWord(text.charAt(s - 1))) {
            s--;
        }
        while (e < text.length() && isWord(text.charAt(e))) {
            e++;
        }
        return text.substring(s, e);
    }

    private static boolean isWord(char c) {
        return Character.isLetterOrDigit(c) || c == '_' || c == ':' || c == '.' || c == '-' || c == '@' || c == '~';
    }

    private static String context(String text, int start, int end) {
        int i = end;
        while (i < text.length() && (text.charAt(i) == ' ' || text.charAt(i) == '"' || text.charAt(i) == '\'')) {
            i++;
        }
        if (i < text.length() && text.charAt(i) == ':') {
            return "field";
        }
        if (i < text.length() && text.charAt(i) == '(') {
            return "function";
        }
        int j = start - 1;
        while (j >= 0 && (text.charAt(j) == ' ' || text.charAt(j) == '"' || text.charAt(j) == '\'')) {
            j--;
        }
        if (j >= 4 && text.charAt(j) == ':' && text.startsWith("type", j - 4)) {
            return "type";
        }
        return "";
    }

    private static String esc(String s) {
        return s.replace("&", "&amp;").replace("<", "&lt;").replace(">", "&gt;").replace("\"", "&quot;");
    }

    private static List<JsonObject> list(JsonObject m, String key, String w) {
        List<JsonObject> res = new ArrayList<>();
        if (m == null || !m.has(key) || !m.get(key).isJsonObject()) {
            return res;
        }
        JsonElement v = m.getAsJsonObject(key).get(w);
        if (v != null && v.isJsonArray()) {
            for (JsonElement x : v.getAsJsonArray()) {
                if (x.isJsonObject()) {
                    res.add(x.getAsJsonObject());
                }
            }
        }
        return res;
    }

    private static String str(JsonObject o, String k) {
        JsonElement v = o.get(k);
        return v == null || v.isJsonNull() ? "" : v.getAsString();
    }

    /** doc returns the documentation of a word as HTML, null if unknown. */
    static @Nullable String doc(String w, String ctx) {
        JsonObject h = index();
        List<JsonObject> terms = list(h, "terms", w);
        List<JsonObject> fields = list(h, "fields", w);
        String fn = null;
        if (h.has("functions") && h.getAsJsonObject("functions").has(w)) {
            fn = h.getAsJsonObject("functions").get(w).getAsString();
        }
        boolean type = false;
        if (h.has("types")) {
            JsonArray ts = h.getAsJsonArray("types");
            for (JsonElement t : ts) {
                if (t.getAsString().equals(w)) {
                    type = true;
                    break;
                }
            }
        }
        String url = h.has("url") ? h.get("url").getAsString() : "https://github.com/mandelsoft/picture/blob/main/README.md";
        String kind;
        StringBuilder b = new StringBuilder();
        if ("function".equals(ctx) && fn != null) {
            kind = "function";
            b.append("<p>").append(esc(fn)).append("</p>");
            b.append(link(url, "functions", "Online help: Functions"));
        } else {
            if (type && !"field".equals(ctx)) {
                kind = "element type";
            } else if (!fields.isEmpty()) {
                kind = "field";
            } else if (fn != null) {
                kind = "function";
            } else if (!terms.isEmpty()) {
                kind = "value";
            } else {
                return null;
            }
            // a field: the description of the model first, then the tables
            if ("field".equals(kind) && "field".equals(ctx)) {
                for (JsonObject f : fields.subList(0, Math.min(3, fields.size()))) {
                    String d = str(f, "doc");
                    b.append("<p>").append(esc(d.isEmpty() ? "(no description)" : d)).append("</p>");
                    b.append("<p style='color:gray'>field of ").append(esc(str(f, "owner"))).append("</p>");
                }
            }
            for (JsonObject t : terms.subList(0, Math.min(3, terms.size()))) {
                b.append("<p>").append(esc(str(t, "text"))).append("</p>");
                b.append("<p style='color:gray'>").append(esc(str(t, "section"))).append("</p>");
            }
            if (terms.isEmpty() && !"field".equals(ctx)) {
                for (JsonObject f : fields.subList(0, Math.min(3, fields.size()))) {
                    String d = str(f, "doc");
                    b.append("<p>").append(esc(d.isEmpty() ? "(no description)" : d)).append("</p>");
                    b.append("<p style='color:gray'>field of ").append(esc(str(f, "owner"))).append("</p>");
                }
                if (fn != null) {
                    b.append("<p>").append(esc(fn)).append("</p>");
                }
            }
            if (!terms.isEmpty()) {
                b.append(link(url, str(terms.get(0), "anchor"), "Online help: " + str(terms.get(0), "section")));
            } else if (fn != null) {
                b.append(link(url, "functions", "Online help: Functions"));
            }
        }
        return "<div class='definition'><pre><b>" + esc(w) + "</b> <i>" + esc(kind) + "</i></pre></div><div class='content'>" + b + "</div>";
    }

    private static String link(String url, String anchor, String text) {
        return "<p><a href=\"" + esc(url + (anchor.isEmpty() ? "" : "#" + anchor)) + "\">" + esc(text) + " →</a></p>";
    }
}
