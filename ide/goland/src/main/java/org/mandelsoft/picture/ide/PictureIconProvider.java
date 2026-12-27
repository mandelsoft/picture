package org.mandelsoft.picture.ide;

import com.intellij.ide.FileIconProvider;
import com.intellij.openapi.project.DumbAware;
import com.intellij.openapi.project.Project;
import com.intellij.openapi.vfs.VirtualFile;
import org.jetbrains.annotations.NotNull;
import org.jetbrains.annotations.Nullable;

import javax.swing.Icon;

/**
 * The icon of YAML and JSON files that are picture descriptions.
 */
public final class PictureIconProvider implements FileIconProvider, DumbAware {
    @Override
    public @Nullable Icon getIcon(@NotNull VirtualFile file, int flags, @Nullable Project project) {
        String ext = file.getExtension();
        if (ext == null || ext.equalsIgnoreCase("pic")) {
            return null; // the icon of the file type
        }
        return Descriptions.is(file) ? Descriptions.ICON : null;
    }
}
