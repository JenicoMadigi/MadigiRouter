<?php
/**
 * MAR OTA service proxy (superwork.madigi.com/MRA/ota/index.php).
 *
 * Forwards the documented OTA API — /manager-app-service/**, the presigned
 * PUT /presignedUploadUrl and every other path of otad — to the local otad
 * process on 127.0.0.1:18090. nginx passes the path after index.php as
 * PATH_INFO, so the client's base URL is:
 *
 *     http://superwork.madigi.com/MRA/ota/index.php
 *
 * and the URLs otad builds for downloads and presigned uploads (PublicURL is
 * the same base) come back through this proxy. Requests and responses are
 * streamed, so large installers do not need to fit in memory.
 */
declare(strict_types=1);

const OTA_UPSTREAM = 'http://127.0.0.1:18090';

$method = $_SERVER['REQUEST_METHOD'] ?? 'GET';
$path = $_SERVER['PATH_INFO'] ?? '/';
$query = $_SERVER['QUERY_STRING'] ?? '';
if ($path === '' || $path[0] !== '/') {
    $path = '/' . $path;
}

$headers = [];
foreach ($_SERVER as $key => $value) {
    if (strncmp($key, 'HTTP_', 5) === 0) {
        $name = str_replace('_', '-', substr($key, 5));
        // Hop-by-hop headers are the proxy's own business.
        if (in_array(strtolower($name), ['host', 'connection', 'content-length', 'accept-encoding', 'transfer-encoding'], true)) {
            continue;
        }
        $headers[] = $name . ': ' . $value;
    }
}
if (!empty($_SERVER['CONTENT_TYPE'])) {
    $headers[] = 'Content-Type: ' . $_SERVER['CONTENT_TYPE'];
}

$target = OTA_UPSTREAM . $path . ($query !== '' ? '?' . $query : '');
$body = null;

$ch = curl_init($target);
$responseHeaders = [];

curl_setopt_array($ch, [
    CURLOPT_CUSTOMREQUEST => $method,
    CURLOPT_HTTPHEADER => array_merge($headers, ['Expect:']),
    CURLOPT_FOLLOWLOCATION => false,
    CURLOPT_HEADERFUNCTION => function ($ch, string $line) use (&$responseHeaders): int {
        $trimmed = trim($line);
        if ($trimmed !== '' && strpos($trimmed, ':') !== false) {
            [$name, $value] = explode(':', $trimmed, 2);
            $responseHeaders[strtolower(trim($name))] = trim($value);
        }
        return strlen($line);
    },
    CURLOPT_WRITEFUNCTION => function ($ch, string $chunk): int {
        echo $chunk;
        if (function_exists('flush')) {
            @flush();
        }
        return strlen($chunk);
    },
]);

// Stream request bodies (PUT uploads, JSON POST) straight from php://input.
$length = isset($_SERVER['CONTENT_LENGTH']) && $_SERVER['CONTENT_LENGTH'] !== '' ? (int)$_SERVER['CONTENT_LENGTH'] : null;
if (in_array($method, ['POST', 'PUT', 'PATCH'], true)) {
    $body = fopen('php://input', 'rb');
    curl_setopt($ch, CURLOPT_UPLOAD, true);
    curl_setopt($ch, CURLOPT_INFILE, $body);
    if ($length !== null) {
        curl_setopt($ch, CURLOPT_INFILESIZE, $length);
    }
}

@set_time_limit(0);
$ok = curl_exec($ch);
if ($ok === false && !headers_sent()) {
    http_response_code(502);
    header('Content-Type: application/json; charset=utf-8');
    echo json_encode([
        'id' => bin2hex(random_bytes(16)),
        'code' => 5031,
        'message' => 'Service unavailable',
        'timestamp' => (int)(microtime(true) * 1000),
        'error' => null,
        'data' => null,
    ]);
    curl_close($ch);
    if (is_resource($body)) {
        fclose($body);
    }
    exit;
}

$status = (int)curl_getinfo($ch, CURLINFO_RESPONSE_CODE);
curl_close($ch);
if (is_resource($body)) {
    fclose($body);
}
http_response_code($status > 0 ? $status : 502);
foreach (['content-type', 'cache-control', 'allow', 'last-modified', 'content-range', 'accept-ranges'] as $pass) {
    if (isset($responseHeaders[$pass])) {
        header(($pass === 'content-type' ? 'Content-Type' : ucwords(str_replace('-', ' ', $pass))) . ': ' . $responseHeaders[$pass]);
    }
}
