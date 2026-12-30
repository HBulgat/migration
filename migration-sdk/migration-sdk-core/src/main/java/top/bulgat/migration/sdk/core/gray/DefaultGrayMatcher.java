package top.bulgat.migration.sdk.core.gray;

import com.alibaba.fastjson2.JSONArray;
import com.fasterxml.jackson.databind.JsonNode;
import com.fasterxml.jackson.databind.ObjectMapper;
import io.burt.jmespath.Expression;
import io.burt.jmespath.JmesPath;
import io.burt.jmespath.jackson.JacksonRuntime;
import java.nio.charset.StandardCharsets;
import java.util.Collections;
import java.util.HashSet;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import java.util.Set;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import top.bulgat.migration.sdk.core.model.GrayConfig;
import top.bulgat.migration.sdk.core.model.GrayRuleType;
import top.bulgat.migration.sdk.core.spi.GrayMatcher;

/**
 * 默认灰度匹配器，支持百分比、名单和表达式规则。
 */
public class DefaultGrayMatcher implements GrayMatcher {

    private static final Logger log = LoggerFactory.getLogger(DefaultGrayMatcher.class);
    private static final int MAX_CACHE_SIZE = 512;
    private static final JmesPath<JsonNode> PARSER = new JacksonRuntime();
    private static final Map<String, Expression<JsonNode>> EXPRESSION_CACHE = Collections.synchronizedMap(
            new LinkedHashMap<>(64, 0.75f, true) {
                @Override
                protected boolean removeEldestEntry(Map.Entry<String, Expression<JsonNode>> eldest) {
                    return size() > MAX_CACHE_SIZE;
                }
            });
    private static final Map<String, Set<String>> COLLECTION_CACHE = Collections.synchronizedMap(
            new LinkedHashMap<>(64, 0.75f, true) {
                @Override
                protected boolean removeEldestEntry(Map.Entry<String, Set<String>> eldest) {
                    return size() > MAX_CACHE_SIZE;
                }
            });
    private static final ObjectMapper OBJECT_MAPPER = new ObjectMapper();

    /**
     * 评估所有启用的灰度规则：黑名单优先否决，其余正向规则（白名单/表达式/百分比）任一命中即返回 true；
     * 若仅配置了黑名单规则且未命中黑名单，则返回 true。
     *
     * @param rules  灰度规则
     * @param params 灰度参数
     * @return 命中灰度时返回 true
     */
    @Override
    public boolean match(List<GrayConfig> rules, Map<String, Object> params) {
        if (rules == null || rules.isEmpty()) {
            return false;
        }

        Map<String, Object> safeParams = params == null ? Collections.emptyMap() : params;
        boolean hasBlacklistRule = false;
        boolean hasPositiveRule = false;
        boolean positiveMatched = false;

        for (GrayConfig rule : rules) {
            if (rule == null || !Boolean.TRUE.equals(rule.getEnable())) {
                continue;
            }
            GrayRuleType type;
            try {
                type = GrayRuleType.fromValue(rule.getRuleType());
            } catch (Exception ex) {
                log.warn("skip invalid gray rule type, type={}", rule.getRuleType());
                continue;
            }

            if (type == GrayRuleType.BLACKLIST) {
                hasBlacklistRule = true;
                if (matchCollection(rule.getRuleValue(), safeParams)) {
                    return false;
                }
                continue;
            }

            hasPositiveRule = true;
            if (!positiveMatched) {
                switch (type) {
                    case PERCENTAGE:
                        positiveMatched = matchPercentage(rule.getRuleValue(), safeParams);
                        break;
                    case WHITELIST:
                        positiveMatched = matchCollection(rule.getRuleValue(), safeParams);
                        break;
                    case EXPRESSION:
                        positiveMatched = matchExpression(rule.getRuleValue(), safeParams);
                        break;
                    default:
                        break;
                }
            }
        }
        if (hasPositiveRule) {
            return positiveMatched;
        }
        return hasBlacklistRule;
    }

    /**
     * 通过哈希稳定主体值到 [0, 99] 区间来匹配百分比规则。
     *
     * @param ruleValue 百分比文本
     * @param params    灰度参数
     * @return 匹配结果
     */
    private boolean matchPercentage(String ruleValue, Map<String, Object> params) {
        int percentage;
        try {
            percentage = Integer.parseInt(ruleValue);
        } catch (Exception ex) {
            log.warn("invalid percentage rule value, value={}", ruleValue);
            return false;
        }
        if (percentage <= 0) {
            return false;
        }
        if (percentage >= 100) {
            return true;
        }

        String subject = extractSubject(params);
        int bucket = fnv1aBucket(subject);
        return bucket < percentage;
    }

    /**
     * 使用与 Go SDK 一致的 FNV-1a 32-bit 哈希算法计算 [0, 99] 稳定桶位。
     */
    static int fnv1aBucket(String subject) {
        int hash = 0x811c9dc5;
        byte[] bytes = subject.getBytes(StandardCharsets.UTF_8);
        for (byte b : bytes) {
            hash ^= (b & 0xff);
            hash *= 0x01000193;
        }
        return Integer.remainderUnsigned(hash, 100);
    }

    /**
     * 匹配由 JSON 数组表示的白名单或黑名单规则（同时兼容字符串与数字元素）。
     *
     * @param ruleValue JSON 数组文本
     * @param params    灰度参数
     * @return 主体存在于集合中时返回 true
     */
    private boolean matchCollection(String ruleValue, Map<String, Object> params) {
        if (ruleValue == null || ruleValue.isBlank()) {
            return false;
        }
        String subject = extractSubject(params);
        try {
            Set<String> values = getOrParseCollection(ruleValue);
            return values.contains(subject);
        } catch (Exception ex) {
            log.warn("invalid list rule value, value={}", ruleValue);
        }
        return false;
    }

    private Set<String> getOrParseCollection(String ruleValue) {
        Set<String> cached = COLLECTION_CACHE.get(ruleValue);
        if (cached != null) {
            return cached;
        }
        JSONArray array = JSONArray.parseArray(ruleValue);
        Set<String> normalized = new HashSet<>();
        if (array != null) {
            for (Object item : array) {
                if (item != null) {
                    normalized.add(String.valueOf(item));
                }
            }
        }
        Set<String> immutable = Collections.unmodifiableSet(normalized);
        COLLECTION_CACHE.put(ruleValue, immutable);
        return immutable;
    }

    /**
     * 使用 JMESPath 计算表达式规则。
     *
     * @param expressionText 表达式文本
     * @param params         灰度参数
     * @return 表达式结果
     */
    private boolean matchExpression(String expressionText, Map<String, Object> params) {
        if (expressionText == null || expressionText.isBlank()) {
            return false;
        }
        try {
            Expression<JsonNode> expression = getOrCompileExpression(expressionText);
            JsonNode input = OBJECT_MAPPER.valueToTree(params);
            JsonNode result = expression.search(input);
            return result != null && result.asBoolean();
        } catch (Exception ex) {
            log.warn("JMESPath rule evaluate failed, expression={}", expressionText, ex);
            return false;
        }
    }

    private Expression<JsonNode> getOrCompileExpression(String expressionText) {
        Expression<JsonNode> cached = EXPRESSION_CACHE.get(expressionText);
        if (cached != null) {
            return cached;
        }
        Expression<JsonNode> compiled = PARSER.compile(expressionText);
        EXPRESSION_CACHE.put(expressionText, compiled);
        return compiled;
    }

    /**
     * 提取稳定主体标识，用于哈希和名单匹配。
     *
     * @param params 灰度参数
     * @return 主体文本
     */
    private String extractSubject(Map<String, Object> params) {
        Object subject = params.get("userId");
        if (subject == null) {
            subject = params.get("user_id");
        }
        if (subject == null) {
            subject = params.get("uid");
        }
        if (subject == null) {
            subject = params.get("id");
        }

        return subject != null ? String.valueOf(subject) : params.toString();
    }
}
