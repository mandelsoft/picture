package org.mandelsoft.picture.ide;

import com.intellij.lang.annotation.AnnotationHolder;
import com.intellij.lang.annotation.ExternalAnnotator;
import com.intellij.lang.annotation.HighlightSeverity;
import com.intellij.openapi.editor.Document;
import com.intellij.openapi.util.TextRange;
import com.intellij.openapi.vfs.VirtualFile;
import com.intellij.psi.PsiDocumentManager;
import com.intellij.psi.PsiFile;
import org.jetbrains.annotations.NotNull;
import org.jetbrains.annotations.Nullable;

import java.util.List;

/**
 * The errors of the renderer (reported by the preview) as annotations of
 * the description: underlined, in the error stripe, with the message as
 * tooltip, and in the navigation to the next error.
 */
public final class PictureErrorAnnotator extends ExternalAnnotator<List<Problems.Problem>, List<Problems.Problem>> {
    @Override
    public @Nullable List<Problems.Problem> collectInformation(@NotNull PsiFile file) {
        VirtualFile vf = file.getVirtualFile();
        if (vf == null) {
            return null;
        }
        Problems.Snapshot s = vf.getUserData(Problems.KEY);
        Document doc = PsiDocumentManager.getInstance(file.getProject()).getDocument(file);
        if (s == null || doc == null || s.problems().isEmpty() || s.stamp() != doc.getModificationStamp()) {
            // no problems, or of another text
            return null;
        }
        return s.problems();
    }

    @Override
    public @Nullable List<Problems.Problem> doAnnotate(List<Problems.Problem> problems) {
        return problems;
    }

    @Override
    public void apply(@NotNull PsiFile file, List<Problems.Problem> problems, @NotNull AnnotationHolder holder) {
        Document doc = PsiDocumentManager.getInstance(file.getProject()).getDocument(file);
        if (doc == null || problems == null) {
            return;
        }
        for (Problems.Problem p : problems) {
            if (p.line() < 1 || p.line() > doc.getLineCount()) {
                continue;
            }
            int ls = doc.getLineStartOffset(p.line() - 1);
            int le = doc.getLineEndOffset(p.line() - 1);
            CharSequence text = doc.getCharsSequence();
            int start = ls;
            int end = le;
            if (p.column() > 0) {
                start = Math.min(le, ls + p.column() - 1);
                // the word at the position
                end = start;
                while (end < le && !Character.isWhitespace(text.charAt(end)) && ",;[]{}".indexOf(text.charAt(end)) < 0) {
                    end++;
                }
            } else {
                // the line without its indentation
                while (start < le && Character.isWhitespace(text.charAt(start))) {
                    start++;
                }
            }
            if (end <= start) {
                end = Math.min(doc.getTextLength(), start + 1);
                if (end <= start) {
                    start = Math.max(0, end - 1);
                }
            }
            holder.newAnnotation(HighlightSeverity.ERROR, p.message())
                    .range(new TextRange(start, end))
                    .create();
        }
    }
}
