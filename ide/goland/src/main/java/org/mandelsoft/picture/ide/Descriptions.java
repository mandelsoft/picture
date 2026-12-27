package org.mandelsoft.picture.ide;

import com.intellij.openapi.util.IconLoader;
import com.intellij.openapi.util.Key;
import com.intellij.openapi.vfs.VirtualFile;
import org.jetbrains.annotations.NotNull;

import javax.swing.Icon;
import java.nio.charset.StandardCharsets;
import java.util.Locale;
import java.util.regex.Pattern;

/**
 * The recognition of picture descriptions: .pic files, and YAML and JSON
 * files with the top level keys of the picture model (elements, include,
 * components, types) that are not other known formats.
 */
public final class Descriptions {
    public static final Icon ICON = IconLoader.getIcon("/icons/picture.svg", Descriptions.class);

    // a key of the picture model at the top level of a YAML file
    private static final Pattern YAML = Pattern.compile("(?m)^(elements|include|components|types)\\s*:");
    // a key of the picture model in a JSON object
    private static final Pattern JSON = Pattern.compile("^\\s*\\{[\\s\\S]*\"(elements|include|components|types)\"\\s*:");
    // the top level keys of other formats with these keys: Kubernetes
    // resources, OpenAPI, AsyncAPI and Swagger specifications
    private static final Pattern OTHER = Pattern.compile("(?m)^\\s*\"?(apiVersion|kind|openapi|asyncapi|swagger)\"?\\s*:");
    private static final long MAX = 4 << 20;

    private static final Key<Long> STAMP = Key.create("picture.description.stamp");
    private static final Key<Boolean> RESULT = Key.create("picture.description");

    private Descriptions() {
    }

    /** is reports whether a file is a picture description (cached by the modification stamp). */
    public static boolean is(@NotNull VirtualFile file) {
        if (file.isDirectory() || !file.isInLocalFileSystem()) {
            return false;
        }
        String ext = file.getExtension();
        if (ext == null) {
            return false;
        }
        Pattern p;
        switch (ext.toLowerCase(Locale.ROOT)) {
            case "pic":
                return true;
            case "yaml":
            case "yml":
                p = YAML;
                break;
            case "json":
                p = JSON;
                break;
            default:
                return false;
        }
        long stamp = file.getModificationStamp();
        Long cached = file.getUserData(STAMP);
        if (cached != null && cached == stamp) {
            return Boolean.TRUE.equals(file.getUserData(RESULT));
        }
        boolean res = false;
        if (file.getLength() <= MAX) {
            try {
                String text = new String(file.contentsToByteArray(), StandardCharsets.UTF_8);
                res = p.matcher(text).find() && !OTHER.matcher(text).find();
            } catch (Exception e) {
                res = false;
            }
        }
        file.putUserData(RESULT, res);
        file.putUserData(STAMP, stamp);
        return res;
    }
}
