package io.charlie.web.utils.similarity.strategy;

import io.charlie.web.utils.similarity.factory.LanguageStrategy;
import io.charlie.web.utils.similarity.language.python.Python3Lexer;
import io.charlie.web.utils.similarity.language.python.Python3Parser;
import io.charlie.web.utils.similarity.utils.TokenParseSupport;
import io.charlie.web.utils.similarity.utils.TokenParseSupport.ParsedTokens;
import lombok.extern.slf4j.Slf4j;
import org.antlr.v4.runtime.CharStreams;
import org.antlr.v4.runtime.CommonTokenStream;
import org.antlr.v4.runtime.Vocabulary;
import org.antlr.v4.runtime.atn.PredictionMode;
import org.springframework.stereotype.Component;

import java.util.ArrayList;
import java.util.List;
import java.util.concurrent.ConcurrentMap;

@Slf4j
@Component("pythonLanguageStrategy")
public class PythonLanguageStrategy implements LanguageStrategy {
    private final Vocabulary vocabulary;
    private final ConcurrentMap<String, ParsedTokens> tokenCache;

    public PythonLanguageStrategy() {
        this.vocabulary = Python3Lexer.VOCABULARY;
        this.tokenCache = TokenParseSupport.newCache();
    }

    @Override
    public List<Integer> getTokenInfo(String code) {
        return TokenParseSupport.copyTypes(load(code));
    }

    /**
     * 解析 Python 源码并整理成可比对的 token。
     * 注释正文词法阶段已经丢弃，但文件头注释仍会留下一个换行，这里把它去掉。
     */
    private ParsedTokens load(String code) {
        return TokenParseSupport.load(tokenCache, "python", code, this::parseTokens);
    }

    private ParsedTokens parseTokens(String code) {
        List<Integer> types = new ArrayList<>();
        List<String> texts = new ArrayList<>();
        try {
            Python3Lexer lexer = new Python3Lexer(CharStreams.fromString(code));
            TokenParseSupport.setupErrorListener(lexer, log);
            CommonTokenStream tokens = new CommonTokenStream(lexer);
            Python3Parser parser = new Python3Parser(tokens);
            TokenParseSupport.setupErrorListener(parser, log);
            parser.getInterpreter().setPredictionMode(PredictionMode.SLL);

            Python3Parser.File_inputContext tree;
            try {
                tree = parser.file_input();
            } catch (Exception e) {
                parser.reset();
                parser.getInterpreter().setPredictionMode(PredictionMode.LL);
                tree = parser.file_input();
            }
            TokenParseSupport.traverse(tree, types, texts);
        } catch (Exception e) {
            log.warn("解析Python代码失败，尝试词法分析: {}", e.getMessage());
            types.clear();
            texts.clear();
            if (!TokenParseSupport.fallbackToLexer(new Python3Lexer(CharStreams.fromString(code)), log, types, texts)) {
                return ParsedTokens.EMPTY;
            }
        }
        stripLayoutNewlines(types, texts);
        return new ParsedTokens(types, texts);
    }

    /**
     * 去掉不改变程序结构的换行。
     * Python 把注释行后的换行留在默认通道里，文件头多一行注释就会让原本相同的代码掉到 98% 左右。
     */
    private void stripLayoutNewlines(List<Integer> types, List<String> texts) {
        List<Integer> foldedTypes = new ArrayList<>(types.size());
        List<String> foldedTexts = new ArrayList<>(texts.size());
        for (int i = 0; i < types.size(); i++) {
            int type = types.get(i);
            if (type == Python3Lexer.NEWLINE && !foldedTypes.isEmpty()
                    && foldedTypes.get(foldedTypes.size() - 1) == Python3Lexer.NEWLINE) {
                continue;
            }
            foldedTypes.add(type);
            foldedTexts.add(texts.get(i));
        }
        int from = 0;
        int to = foldedTypes.size();
        while (from < to && foldedTypes.get(from) == Python3Lexer.NEWLINE) {
            from++;
        }
        while (to > from && foldedTypes.get(to - 1) == Python3Lexer.NEWLINE) {
            to--;
        }
        types.clear();
        texts.clear();
        types.addAll(foldedTypes.subList(from, to));
        texts.addAll(foldedTexts.subList(from, to));
    }

    @Override
    public List<String> getTokenNames(List<Integer> tokenValues) {
        return TokenParseSupport.tokenNames(vocabulary, tokenValues);
    }

    @Override
    public List<String> getTokenTexts(List<Integer> tokenValues, String code) {
        return TokenParseSupport.copyTexts(load(code), tokenValues, log, "Python");
    }
}
