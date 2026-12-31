package org.mandelsoft.picture.ide;

import com.google.gson.Gson;
import com.google.gson.JsonArray;
import com.google.gson.JsonElement;
import com.google.gson.JsonObject;
import com.google.gson.JsonParser;
import com.intellij.codeInsight.daemon.DaemonCodeAnalyzer;
import com.intellij.openapi.application.ApplicationManager;
import com.intellij.openapi.application.ReadAction;
import com.intellij.openapi.editor.Document;
import com.intellij.openapi.editor.EditorFactory;
import com.intellij.openapi.editor.event.CaretEvent;
import com.intellij.openapi.editor.event.CaretListener;
import com.intellij.openapi.editor.event.DocumentEvent;
import com.intellij.openapi.editor.event.DocumentListener;
import com.intellij.openapi.fileEditor.FileDocumentManager;
import com.intellij.openapi.diagnostic.Logger;
import com.intellij.openapi.fileEditor.FileEditor;
import com.intellij.openapi.fileEditor.FileEditorManager;
import com.intellij.openapi.fileEditor.FileEditorState;
import com.intellij.openapi.fileEditor.OpenFileDescriptor;
import com.intellij.openapi.fileEditor.TextEditor;
import com.intellij.openapi.project.Project;
import com.intellij.openapi.util.Disposer;
import com.intellij.openapi.util.UserDataHolderBase;
import com.intellij.openapi.vfs.LocalFileSystem;
import com.intellij.openapi.vfs.VirtualFile;
import com.intellij.openapi.vfs.VirtualFileManager;
import com.intellij.openapi.vfs.newvfs.BulkFileListener;
import com.intellij.openapi.vfs.newvfs.events.VFileEvent;
import com.intellij.psi.PsiFile;
import com.intellij.psi.PsiManager;
import com.intellij.ui.jcef.JBCefBrowser;
import com.intellij.ui.jcef.JBCefBrowserBase;
import com.intellij.ui.jcef.JBCefJSQuery;
import com.intellij.util.Alarm;
import org.cef.browser.CefBrowser;
import org.cef.browser.CefFrame;
import org.cef.handler.CefLoadHandlerAdapter;
import org.jetbrains.annotations.NotNull;
import org.jetbrains.annotations.Nullable;

import javax.swing.JComponent;
import java.beans.PropertyChangeListener;
import java.io.File;
import java.io.IOException;
import java.io.InputStream;
import java.net.URI;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Path;
import java.nio.file.StandardCopyOption;
import java.util.ArrayList;
import java.util.Base64;
import java.util.List;
import java.util.Locale;
import java.util.Set;
import java.util.concurrent.ConcurrentHashMap;

/**
 * The preview of a picture description: the picture rendered by the
 * WebAssembly renderer of the browser version in a JCEF browser, the errors
 * below it, and the navigation between the picture and the descriptions.
 * The included descriptions and images are read by the IDE (also the
 * unsaved texts of open editors).
 */
public final class PicturePreview extends UserDataHolderBase implements FileEditor {
    private static final Logger LOG = Logger.getInstance(PicturePreview.class);
    private static final Gson GSON = new Gson();
    private static final String[] RESOURCES = {"preview.html", "picture.js", "wasm_exec.js", "picture.wasm.js", "doc.html"};
    private static Path pageDir;

    private final Project project;
    private final VirtualFile file;
    private final TextEditor text;
    private final Document document;
    private final JBCefBrowser browser;
    private final JBCefJSQuery query;
    private final Alarm alarm;
    // the URLs of the included descriptions and images of the last rendering
    private final Set<String> loaded = ConcurrentHashMap.newKeySet();
    private volatile boolean ready;
    private volatile long quietCaret;
    // the word whose help is shown
    private String helpWord = "";

    public PicturePreview(Project project, VirtualFile file, TextEditor text) {
        this.project = project;
        this.file = file;
        this.text = text;
        this.document = FileDocumentManager.getInstance().getDocument(file);
        this.browser = new JBCefBrowser();
        this.query = JBCefJSQuery.create((JBCefBrowserBase) browser);
        this.alarm = new Alarm(Alarm.ThreadToUse.SWING_THREAD, this);
        Disposer.register(this, browser);
        Disposer.register(this, query);

        query.addHandler(this::request);
        browser.getJBCefClient().addLoadHandler(new CefLoadHandlerAdapter() {
            @Override
            public void onLoadEnd(CefBrowser b, CefFrame frame, int status) {
                if (!frame.isMain()) {
                    return;
                }
                String bridge = "window.ideQuery = function(req) { return new Promise(function(ok, fail) { "
                        + query.inject("req", "function(r) { ok(r); }", "function(c, m) { fail(new Error(m)); }")
                        + " }); }; if (window.ideReady) window.ideReady();";
                b.executeJavaScript(bridge, b.getURL(), 0);
                ready = true;
                ApplicationManager.getApplication().invokeLater(() -> render());
            }
        }, browser.getCefBrowser());

        try {
            browser.loadURL(pageDir().resolve("preview.html").toUri().toString());
        } catch (IOException e) {
            browser.loadHTML("<p>cannot prepare the preview: " + e.getMessage() + "</p>");
        }

        if (document != null) {
            document.addDocumentListener(new DocumentListener() {
                @Override
                public void documentChanged(@NotNull DocumentEvent event) {
                    schedule();
                }
            }, this);
        }
        // included descriptions changed in editors or on the disk
        EditorFactory.getInstance().getEventMulticaster().addDocumentListener(new DocumentListener() {
            @Override
            public void documentChanged(@NotNull DocumentEvent event) {
                if (event.getDocument() != document) {
                    changed(FileDocumentManager.getInstance().getFile(event.getDocument()));
                }
            }
        }, this);
        project.getMessageBus().connect(this).subscribe(VirtualFileManager.VFS_CHANGES, new BulkFileListener() {
            @Override
            public void after(@NotNull List<? extends VFileEvent> events) {
                for (VFileEvent e : events) {
                    changed(e.getFile());
                }
            }
        });
        // the caret: the elements of its line are highlighted
        EditorFactory.getInstance().getEventMulticaster().addCaretListener(new CaretListener() {
            @Override
            public void caretPositionChanged(@NotNull CaretEvent event) {
                if (System.currentTimeMillis() < quietCaret) {
                    return;
                }
                VirtualFile f = FileDocumentManager.getInstance().getFile(event.getEditor().getDocument());
                if (f == null) {
                    return;
                }
                int line = event.getNewPosition().line + 1;
                JsonObject o = new JsonObject();
                o.addProperty("line", line);
                if (f.equals(file)) {
                    send("ide.caret(" + o + ")");
                    help(event.getEditor().getDocument(), event.getEditor().logicalPositionToOffset(event.getNewPosition()));
                } else if (url(f) != null && loaded.contains(url(f))) {
                    o.addProperty("url", url(f));
                    send("ide.caret(" + o + ")");
                }
            }
        }, this);
    }

    private void changed(@Nullable VirtualFile f) {
        if (f == null || f.isDirectory()) {
            return;
        }
        String u = url(f);
        if (u != null && loaded.contains(u)) {
            send("ide.drop(" + GSON.toJson(u) + ")");
            schedule();
        }
    }

    private void schedule() {
        alarm.cancelAllRequests();
        alarm.addRequest(this::render, 300);
    }

    /** render sends the description to the page. */
    private void render() {
        if (!ready || document == null) {
            return;
        }
        JsonObject o = new JsonObject();
        String description = ReadAction.compute(() -> document.getText());
        o.addProperty("text", description);
        o.addProperty("stamp", document.getModificationStamp());
        String ext = file.getExtension() == null ? "" : file.getExtension().toLowerCase(Locale.ROOT);
        o.addProperty("format", ext.equals("pic") ? "pic" : ext.equals("json") ? "json" : "yaml");
        o.addProperty("base", url(file));
        String lib = libraryURL();
        if (lib != null) {
            o.addProperty("library", lib);
        }
        send("ide.render(" + o + ")");
        helpAtCaret();
    }

    private void send(String js) {
        if (ready) {
            CefBrowser b = browser.getCefBrowser();
            b.executeJavaScript("if (window.ide) " + js, b.getURL(), 0);
        }
    }

    /** help shows the help for the word at an offset of the description (in the help pane). */
    private void help(Document d, int offset) {
        try {
            String text = d.getText();
            String w = PictureDocumentationProvider.wordOf(text, offset);
            if (w.equals(helpWord)) {
                return;
            }
            helpWord = w;
            String html = w.isEmpty() ? null : PictureDocumentationProvider.helpAt(text, offset);
            LOG.debug("help for " + w + ": " + (html == null ? "none" : html.length() + " chars"));
            send("ide.help(" + GSON.toJson(html == null ? "" : html) + ", " + GSON.toJson(w) + ")");
        } catch (Throwable e) {
            LOG.warn("PicturePreview: help failed", e);
        }
    }

    /** helpAtCaret shows the help for the word at the caret of the text editor. */
    private void helpAtCaret() {
        if (document == null) {
            return;
        }
        helpWord = "\u0000";
        help(document, text.getEditor().getCaretModel().getOffset());
    }

    /** request answers a request of the page. */
    private JBCefJSQuery.Response request(String req) {
        try {
            JsonObject o = JsonParser.parseString(req).getAsJsonObject();
            switch (o.get("op").getAsString()) {
                case "read":
                    return new JBCefJSQuery.Response(read(o.get("url").getAsString()).toString());
                case "open":
                    open(o.get("url").getAsString(), o.get("line").getAsInt(), o.has("col") ? o.get("col").getAsInt() : 1);
                    return new JBCefJSQuery.Response("{}");
                case "errors":
                    problems(o.get("errors").getAsJsonArray(), o.has("stamp") ? o.get("stamp").getAsLong() : -1);
                    return new JBCefJSQuery.Response("{}");
                case "browse":
                    com.intellij.ide.BrowserUtil.browse(o.get("url").getAsString());
                    return new JBCefJSQuery.Response("{}");
                case "loaded":
                    loaded.clear();
                    for (JsonElement e : o.get("urls").getAsJsonArray()) {
                        loaded.add(e.getAsString());
                    }
                    return new JBCefJSQuery.Response("{}");
                default:
                    return new JBCefJSQuery.Response(null, 1, "unknown request");
            }
        } catch (Exception e) {
            return new JBCefJSQuery.Response(null, 2, String.valueOf(e.getMessage()));
        }
    }

    /** problems records the errors of a rendering (of the text with the modification stamp) for the annotator. */
    private void problems(JsonArray errors, long stamp) {
        List<Problems.Problem> list = new ArrayList<>();
        for (JsonElement e : errors) {
            JsonObject o = e.getAsJsonObject();
            list.add(new Problems.Problem(o.has("line") ? o.get("line").getAsInt() : 0, o.has("col") ? o.get("col").getAsInt() : 0,
                    o.get("message").getAsString()));
        }
        Problems.Snapshot old = file.getUserData(Problems.KEY);
        if (list.isEmpty() && (old == null || old.problems().isEmpty())) {
            return;
        }
        file.putUserData(Problems.KEY, new Problems.Snapshot(stamp, list));
        ApplicationManager.getApplication().invokeLater(() -> {
            if (project.isDisposed()) {
                return;
            }
            PsiFile psi = PsiManager.getInstance(project).findFile(file);
            if (psi != null) {
                DaemonCodeAnalyzer.getInstance(project).restart(psi);
            }
        });
    }

    /** read returns a file of a file URL: its text, or its bytes (images). */
    private JsonObject read(String u) {
        JsonObject res = new JsonObject();
        try {
            Path p = Path.of(URI.create(u));
            VirtualFile vf = LocalFileSystem.getInstance().refreshAndFindFileByNioFile(p);
            if (vf == null || vf.isDirectory()) {
                res.addProperty("ok", false);
                res.addProperty("error", "not found");
                return res;
            }
            String name = vf.getName().toLowerCase(Locale.ROOT);
            String type = name.endsWith(".png") ? "image/png" : name.endsWith(".jpg") || name.endsWith(".jpeg") ? "image/jpeg"
                    : name.endsWith(".gif") ? "image/gif" : "";
            res.addProperty("ok", true);
            if (!type.isEmpty()) {
                res.addProperty("type", type);
                res.addProperty("data", Base64.getEncoder().encodeToString(vf.contentsToByteArray()));
            } else {
                // the text of an open editor (also unsaved)
                String t = ReadAction.compute(() -> {
                    Document d = FileDocumentManager.getInstance().getCachedDocument(vf);
                    try {
                        return d != null ? d.getText() : new String(vf.contentsToByteArray(), StandardCharsets.UTF_8);
                    } catch (IOException e) {
                        throw new RuntimeException(e);
                    }
                });
                res.addProperty("type", name.endsWith(".svg") ? "image/svg+xml" : "text/plain");
                res.addProperty("text", t);
            }
        } catch (Exception e) {
            res.addProperty("ok", false);
            res.addProperty("error", String.valueOf(e.getMessage()));
        }
        return res;
    }

    /** open goes to a position of a description: this one or an included one (in its tab). */
    private void open(String u, int line, int col) {
        // the file is looked up (and loaded into the VFS) in the background,
        // then opened in a tab (also if it is not open yet)
        ApplicationManager.getApplication().executeOnPooledThread(() -> {
            VirtualFile vf;
            try {
                vf = u.equals(url(file)) ? file : LocalFileSystem.getInstance().refreshAndFindFileByNioFile(Path.of(URI.create(u)));
            } catch (Exception e) {
                LOG.warn("picture preview: cannot open " + u, e);
                vf = null;
            }
            if (vf == null || vf.isDirectory()) {
                LOG.warn("picture preview: file not found: " + u);
                send("ide.notice(" + GSON.toJson("cannot open " + u) + ")");
                return;
            }
            VirtualFile target = vf;
            ApplicationManager.getApplication().invokeLater(() -> {
                if (project.isDisposed()) {
                    return;
                }
                quietCaret = System.currentTimeMillis() + 400;
                OpenFileDescriptor d = new OpenFileDescriptor(project, target, Math.max(0, line - 1), Math.max(0, col - 1));
                if (FileEditorManager.getInstance(project).openTextEditor(d, true) == null) {
                    // no text editor (another editor of the file): open and navigate
                    FileEditorManager.getInstance(project).openFile(target, true);
                    d.navigate(true);
                }
            });
        });
    }

    /** url returns the file URL of a local file, null for other files. */
    private static @Nullable String url(@Nullable VirtualFile f) {
        if (f == null || !f.isInLocalFileSystem()) {
            return null;
        }
        try {
            return f.toNioPath().toUri().toString();
        } catch (UnsupportedOperationException e) {
            return null;
        }
    }

    /** libraryURL is the standard library: the first directory of PICTURE_STDLIB, else lib of the project. */
    private @Nullable String libraryURL() {
        List<Path> dirs = new ArrayList<>();
        String env = System.getenv("PICTURE_STDLIB");
        if (env != null) {
            for (String d : env.split(File.pathSeparator)) {
                if (!d.isBlank()) {
                    dirs.add(Path.of(d.trim()));
                }
            }
        }
        if (project.getBasePath() != null) {
            dirs.add(Path.of(project.getBasePath(), "lib"));
        }
        for (Path d : dirs) {
            if (Files.isDirectory(d)) {
                String s = d.toUri().toString();
                return s.endsWith("/") ? s : s + "/";
            }
        }
        return null;
    }

    /** pageDir is the directory of the page of the preview (extracted from the plugin). */
    private static synchronized Path pageDir() throws IOException {
        if (pageDir != null) {
            return pageDir;
        }
        Path dir = Files.createTempDirectory("picture-preview");
        for (String r : RESOURCES) {
            try (InputStream in = PicturePreview.class.getResourceAsStream("/picture-preview/" + r)) {
                if (in == null) {
                    throw new IOException("the resource " + r + " is missing (build the plugin after make web)");
                }
                Files.copy(in, dir.resolve(r), StandardCopyOption.REPLACE_EXISTING);
            }
        }
        dir.toFile().deleteOnExit();
        pageDir = dir;
        return dir;
    }

    // FileEditor

    @Override
    public @NotNull JComponent getComponent() {
        return browser.getComponent();
    }

    @Override
    public @Nullable JComponent getPreferredFocusedComponent() {
        return browser.getComponent();
    }

    @Override
    public @NotNull String getName() {
        return "Preview";
    }

    @Override
    public void setState(@NotNull FileEditorState state) {
    }

    @Override
    public boolean isModified() {
        return false;
    }

    @Override
    public boolean isValid() {
        return file.isValid();
    }

    @Override
    public void addPropertyChangeListener(@NotNull PropertyChangeListener listener) {
    }

    @Override
    public void removePropertyChangeListener(@NotNull PropertyChangeListener listener) {
    }

    @Override
    public @NotNull VirtualFile getFile() {
        return file;
    }

    @Override
    public void dispose() {
        ready = false;
        file.putUserData(Problems.KEY, null);
    }
}
