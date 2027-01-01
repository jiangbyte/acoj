package io.charlie.web.utils.similarity.utils;

import org.antlr.v4.runtime.BaseErrorListener;
import org.antlr.v4.runtime.CommonTokenStream;
import org.antlr.v4.runtime.Lexer;
import org.antlr.v4.runtime.RecognitionException;
import org.antlr.v4.runtime.Recognizer;
import org.antlr.v4.runtime.Token;
import org.antlr.v4.runtime.Vocabulary;
import org.antlr.v4.runtime.tree.ParseTree;
import org.antlr.v4.runtime.tree.TerminalNode;
import org.slf4j.Logger;

import java.nio.charset.StandardCharsets;
import java.security.MessageDigest;
import java.security.NoSuchAlgorithmException;
import java.util.ArrayList;
import java.util.HexFormat;
import java.util.List;
import java.util.concurrent.ConcurrentHashMap;
import java.util.concurrent.ConcurrentMap;
import java.util.function.Function;

/**
 * 五语言共用的分词缓存、通道过滤和错误监听。
 * 缓存键使用 SHA-256，避免 hashCode 碰撞把不同源码串成同一份 token。
 */
public final class TokenParseSupport {
    public static final int CACHE_LIMIT = 1000;

    private TokenParseSupport() {
    }

    public record ParsedTokens(List<Integer> types, List<String> texts) {
        public static final ParsedTokens EMPTY = new ParsedTokens(List.of(), List.of());

        public ParsedTokens {
            types = types == null ? List.of() : List.copyOf(types);
            texts = texts == null ? List.of() : List.copyOf(texts);
        }
    }

    public static String cacheKey(String language, String code) {
        try {
            MessageDigest digest = MessageDigest.getInstance("SHA-256");
            digest.update(language.getBytes(StandardCharsets.UTF_8));
            digest.update((byte) 0);
            digest.update(code.getBytes(StandardCharsets.UTF_8));
            return HexFormat.of().formatHex(digest.digest());
        } catch (NoSuchAlgorithmException e) {
            throw new IllegalStateException("SHA-256 unavailable", e);
        }
    }

    public static ParsedTokens load(ConcurrentMap<String, ParsedTokens> cache, String language, String code,
                                    Function<String, ParsedTokens> parser) {
        if (code == null || code.trim().isEmpty()) {
            return ParsedTokens.EMPTY;
        }
        String key = cacheKey(language, code);
        ParsedTokens cached = cache.get(key);
        if (cached != null) {
            return cached;
        }
        ParsedTokens parsed = parser.apply(code);
        if (parsed == null) {
            parsed = ParsedTokens.EMPTY;
        }
        if (cache.size() < CACHE_LIMIT) {
            cache.putIfAbsent(key, parsed);
            ParsedTokens stored = cache.get(key);
            return stored != null ? stored : parsed;
        }
        return parsed;
    }

    public static ConcurrentMap<String, ParsedTokens> newCache() {
        return new ConcurrentHashMap<>();
    }

    public static void setupErrorListener(Recognizer<?, ?> recognizer, Logger log) {
        recognizer.removeErrorListeners();
        recognizer.addErrorListener(new BaseErrorListener() {
            @Override
            public void syntaxError(Recognizer<?, ?> recognizer, Object offendingSymbol,
                                    int line, int charPositionInLine, String msg, RecognitionException e) {
                log.debug("语法错误 at {}:{} - {}", line, charPositionInLine, msg);
            }
        });
    }

    public static void appendToken(Token token, List<Integer> types, List<String> texts) {
        if (token == null || token.getType() == Token.EOF || token.getChannel() != Token.DEFAULT_CHANNEL) {
            return;
        }
        types.add(token.getType());
        texts.add(token.getText() == null ? "" : token.getText());
    }

    public static void traverse(ParseTree tree, List<Integer> types, List<String> texts) {
        if (tree instanceof TerminalNode terminal) {
            appendToken(terminal.getSymbol(), types, texts);
            return;
        }
        for (int i = 0; i < tree.getChildCount(); i++) {
            traverse(tree.getChild(i), types, texts);
        }
    }

    public static boolean fallbackToLexer(Lexer lexer, Logger log, List<Integer> types, List<String> texts) {
        try {
            setupErrorListener(lexer, log);
            CommonTokenStream tokens = new CommonTokenStream(lexer);
            tokens.fill();
            for (Token token : tokens.getTokens()) {
                appendToken(token, types, texts);
            }
            return true;
        } catch (Exception e) {
            log.error("词法分析也失败: {}", e.getMessage());
            return false;
        }
    }

    public static List<String> tokenNames(Vocabulary vocabulary, List<Integer> tokenValues) {
        List<String> names = new ArrayList<>(tokenValues.size());
        for (Integer tokenValue : tokenValues) {
            String name = vocabulary.getSymbolicName(tokenValue);
            names.add(name != null ? name : "UNKNOWN_" + tokenValue);
        }
        return names;
    }

    public static List<Integer> copyTypes(ParsedTokens parsed) {
        return new ArrayList<>(parsed.types());
    }

    public static List<String> copyTexts(ParsedTokens parsed, List<Integer> tokenValues, Logger log, String language) {
        List<String> texts = new ArrayList<>(parsed.texts());
        if (tokenValues != null && tokenValues.size() != texts.size()) {
            log.debug("{} token 文本与类型数量不一致: types={}, texts={}", language, tokenValues.size(), texts.size());
        }
        return texts;
    }
}
