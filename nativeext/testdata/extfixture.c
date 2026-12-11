/*
 * Test fixture shared library implementing NSGo's native extension ABI v1.
 * Compiled on-demand during `go tool nsgo test ./nativeext` into a temporary
 * directory; never built via cgo.
 */

#include "nsgo_nativeext.h"

#include <stddef.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

#ifdef _WIN32
#  define WIN32_LEAN_AND_MEAN
#  include <windows.h>
#else
#  include <pthread.h>
#endif

static nsgo_nativeext_bytes_v1 bytes_from_cstr(const char *s) {
    nsgo_nativeext_bytes_v1 b;
    b.ptr = (const uint8_t *)s;
    b.len = s ? (uint64_t)strlen(s) : 0;
    return b;
}

static nsgo_nativeext_status_t write_buf(nsgo_nativeext_buffer_v1 *out, const char *data, uint64_t n) {
    if (!out) {
        return n == 0 ? NSGO_NATIVEEXT_OK : NSGO_NATIVEEXT_ERR_BUFFER_TOO_SMALL;
    }
    if (n == 0) {
        out->len = 0;
        return NSGO_NATIVEEXT_OK;
    }
    if (!out->ptr || out->cap < n) {
        out->len = n;
        return NSGO_NATIVEEXT_ERR_BUFFER_TOO_SMALL;
    }
    memcpy(out->ptr, data, (size_t)n);
    out->len = n;
    return NSGO_NATIVEEXT_OK;
}

typedef struct fixture_state {
    nsgo_nativeext_host_v1 host;
    char config[256];
    uint64_t config_len;
    int init_count;
    int activate_count;
    int deactivate_count;
    int destroy_count;
    int task_ok_count;
    int task_cancelled_count;
    int task_disposed_count;
    int release_count;
    uint64_t last_release_tag;
    nsgo_nativeext_handle_t cmd_handle;
    nsgo_nativeext_handle_t ui_handle;
    nsgo_nativeext_handle_t res_handles[4];
    int res_count;
    nsgo_nativeext_status_t bg_log_status;
    nsgo_nativeext_status_t bg_post_status;
    nsgo_nativeext_status_t bg_invoke_status;
    nsgo_nativeext_status_t bg_threadsafe_status;
    char bg_invoke_reply[128];
    uint64_t bg_invoke_reply_len;
} fixture_state;

/* Keep a slot table so stale-call tests can inspect saved host pointers after destroy. */
#define MAX_INSTANCES 32
static fixture_state g_instances[MAX_INSTANCES];
static uint64_t g_next_inst = 0;

static fixture_state *lookup_state(nsgo_nativeext_handle_t inst) {
    if (inst == 0 || inst > MAX_INSTANCES) {
        return NULL;
    }
    return &g_instances[inst - 1];
}

static void on_resource_release(
    nsgo_nativeext_handle_t ext_instance,
    nsgo_nativeext_handle_t resource_handle,
    uintptr_t user_data
) {
    (void)resource_handle;
    fixture_state *st = lookup_state(ext_instance);
    if (!st) {
        return;
    }
    st->release_count++;
    st->last_release_tag = (uint64_t)user_data;
}

static nsgo_nativeext_status_t on_command_handler(
    nsgo_nativeext_handle_t ext_instance,
    nsgo_nativeext_handle_t resource_handle,
    const nsgo_nativeext_bytes_v1 *input,
    nsgo_nativeext_buffer_v1 *output,
    uintptr_t user_data
) {
    (void)resource_handle;
    (void)user_data;
    fixture_state *st = lookup_state(ext_instance);
    if (!st) {
        return NSGO_NATIVEEXT_ERR_INVALID_HANDLE;
    }
    /* Echo "cmd:<input>" */
    const char *prefix = "cmd:";
    uint64_t plen = 4;
    uint64_t ilen = input ? input->len : 0;
    uint64_t total = plen + ilen;
    if (!output || !output->ptr || output->cap < total) {
        if (output) {
            output->len = total;
        }
        return NSGO_NATIVEEXT_ERR_BUFFER_TOO_SMALL;
    }
    memcpy(output->ptr, prefix, (size_t)plen);
    if (ilen > 0 && input->ptr) {
        memcpy(output->ptr + plen, input->ptr, (size_t)ilen);
    }
    output->len = total;
    return NSGO_NATIVEEXT_OK;
}

static void on_posted_task(
    nsgo_nativeext_handle_t ext_instance,
    uint64_t task_id,
    nsgo_nativeext_status_t status,
    uintptr_t user_data
) {
    (void)task_id;
    fixture_state *st = lookup_state(ext_instance);
    if (!st) {
        return;
    }
    if (status == NSGO_NATIVEEXT_OK) {
        st->task_ok_count++;
        /* If user_data == 0xBEEF, invoke host notification service from engine goroutine. */
        if (user_data == 0xBEEFu && (st->host.granted_capabilities & NSGO_NATIVEEXT_CAP_HOST_SERVICE)) {
            nsgo_nativeext_invoke_v1 req;
            memset(&req, 0, sizeof(req));
            req.struct_size = (uint32_t)sizeof(req);
            req.service = bytes_from_cstr("test.events");
            req.method = bytes_from_cstr("task_ran");
            req.payload = bytes_from_cstr("from_engine_task");
            st->host.invoke_host(st->host.host_handle, &req);
        }
    } else if (status == NSGO_NATIVEEXT_ERR_CANCELLED) {
        st->task_cancelled_count++;
    } else if (status == NSGO_NATIVEEXT_ERR_DISPOSED) {
        st->task_disposed_count++;
    }
}

typedef struct bg_args {
    nsgo_nativeext_handle_t instance;
    int invoke_engine;
    int invoke_engine_async;
    int invoke_threadsafe;
    int post_task;
} bg_args;

#ifdef _WIN32
static DWORD WINAPI bg_worker(LPVOID arg)
#else
static void *bg_worker(void *arg)
#endif
{
    bg_args *a = (bg_args *)arg;
    fixture_state *st = lookup_state(a->instance);
    if (st) {
        const char *msg = "hello from bg thread";
        st->bg_log_status = st->host.log(
            st->host.host_handle,
            NSGO_NATIVEEXT_LOG_INFO,
            (const uint8_t *)msg,
            (uint64_t)strlen(msg)
        );
        if (a->post_task) {
            uint64_t tid = 0;
            st->bg_post_status = st->host.post_engine(
                st->host.host_handle,
                on_posted_task,
                (uintptr_t)0xBEEFu,
                &tid
            );
        }
        if (a->invoke_threadsafe) {
            uint8_t out_bytes[64];
            nsgo_nativeext_buffer_v1 out;
            out.ptr = out_bytes;
            out.cap = sizeof(out_bytes);
            out.len = 0;
            nsgo_nativeext_invoke_v1 req;
            memset(&req, 0, sizeof(req));
            req.struct_size = (uint32_t)sizeof(req);
            req.service = bytes_from_cstr("test.concurrent");
            req.method = bytes_from_cstr("ping");
            req.payload = bytes_from_cstr("bg");
            req.output = &out;
            st->bg_threadsafe_status = st->host.invoke_host(st->host.host_handle, &req);
        }
        if (a->invoke_engine) {
            uint8_t out_bytes[128];
            nsgo_nativeext_buffer_v1 out;
            out.ptr = out_bytes;
            out.cap = sizeof(out_bytes);
            out.len = 0;
            nsgo_nativeext_invoke_v1 req;
            memset(&req, 0, sizeof(req));
            req.struct_size = (uint32_t)sizeof(req);
            req.service = bytes_from_cstr("test.engine");
            req.method = bytes_from_cstr("echo");
            req.payload = bytes_from_cstr("from-bg");
            req.output = &out;
            st->bg_invoke_status = st->host.invoke_host(st->host.host_handle, &req);
            if (st->bg_invoke_status == NSGO_NATIVEEXT_OK && out.len < sizeof(st->bg_invoke_reply)) {
                memcpy(st->bg_invoke_reply, out_bytes, (size_t)out.len);
                st->bg_invoke_reply[out.len] = '\0';
                st->bg_invoke_reply_len = out.len;
            }
        }
        if (a->invoke_engine_async) {
            nsgo_nativeext_invoke_v1 req;
            memset(&req, 0, sizeof(req));
            req.struct_size = (uint32_t)sizeof(req);
            req.flags = NSGO_NATIVEEXT_INVOKE_ASYNC;
            req.service = bytes_from_cstr("test.engine");
            req.method = bytes_from_cstr("echo");
            req.payload = bytes_from_cstr("from-bg-async");
            st->bg_invoke_status = st->host.invoke_host(st->host.host_handle, &req);
        }
    }
    free(a);
#ifdef _WIN32
    return 0;
#else
    return NULL;
#endif
}

static nsgo_nativeext_status_t spawn_bg(
    nsgo_nativeext_handle_t instance,
    int post_task,
    int invoke_engine,
    int invoke_engine_async,
    int invoke_threadsafe,
    int join_now
) {
    bg_args *a = (bg_args *)malloc(sizeof(bg_args));
    if (!a) {
        return NSGO_NATIVEEXT_ERR_INTERNAL;
    }
    a->instance = instance;
    a->post_task = post_task;
    a->invoke_engine = invoke_engine;
    a->invoke_engine_async = invoke_engine_async;
    a->invoke_threadsafe = invoke_threadsafe;

#ifdef _WIN32
    HANDLE th = CreateThread(NULL, 0, bg_worker, a, 0, NULL);
    if (!th) {
        free(a);
        return NSGO_NATIVEEXT_ERR_INTERNAL;
    }
    if (join_now) {
        WaitForSingleObject(th, INFINITE);
    }
    CloseHandle(th);
#else
    pthread_t th;
    if (pthread_create(&th, NULL, bg_worker, a) != 0) {
        free(a);
        return NSGO_NATIVEEXT_ERR_INTERNAL;
    }
    if (join_now) {
        pthread_join(th, NULL);
    } else {
        pthread_detach(th);
    }
#endif
    return NSGO_NATIVEEXT_OK;
}

static nsgo_nativeext_status_t fixture_init(
    const nsgo_nativeext_host_v1 *host,
    const nsgo_nativeext_bytes_v1 *config,
    nsgo_nativeext_handle_t *out_instance
) {
    if (!host || !out_instance) {
        return NSGO_NATIVEEXT_ERR_INVALID_ARG;
    }
    uint64_t slot = (g_next_inst % MAX_INSTANCES) + 1;
    g_next_inst++;
    fixture_state *st = &g_instances[slot - 1];
    memset(st, 0, sizeof(*st));
    st->host = *host;
    st->init_count = 1;
    if (config && config->ptr && config->len > 0) {
        uint64_t n = config->len;
        if (n >= sizeof(st->config)) {
            n = sizeof(st->config) - 1;
        }
        memcpy(st->config, config->ptr, (size_t)n);
        st->config[n] = '\0';
        st->config_len = n;
    }
    *out_instance = slot;
    return NSGO_NATIVEEXT_OK;
}

static nsgo_nativeext_status_t fixture_activate(nsgo_nativeext_handle_t instance) {
    fixture_state *st = lookup_state(instance);
    if (!st) {
        return NSGO_NATIVEEXT_ERR_INVALID_HANDLE;
    }
    st->activate_count++;
    if (st->host.granted_capabilities & NSGO_NATIVEEXT_CAP_LOG) {
        const char *msg = "activated";
        st->host.log(st->host.host_handle, NSGO_NATIVEEXT_LOG_INFO, (const uint8_t *)msg, (uint64_t)strlen(msg));
    }
    /* Optionally register a command and UI card if the host exposes those services. */
    if (st->host.granted_capabilities & NSGO_NATIVEEXT_CAP_HOST_SERVICE) {
        nsgo_nativeext_invoke_v1 cmd;
        memset(&cmd, 0, sizeof(cmd));
        cmd.struct_size = (uint32_t)sizeof(cmd);
        cmd.service = bytes_from_cstr("app.commands");
        cmd.method = bytes_from_cstr("register");
        cmd.payload = bytes_from_cstr("id=fixture.greet\ntitle=Greet");
        cmd.callback = on_command_handler;
        cmd.release = on_resource_release;
        cmd.user_data = (uintptr_t)101;
        if (st->host.invoke_host(st->host.host_handle, &cmd) == NSGO_NATIVEEXT_OK) {
            st->cmd_handle = cmd.out_handle;
        }

        nsgo_nativeext_invoke_v1 ui;
        memset(&ui, 0, sizeof(ui));
        ui.struct_size = (uint32_t)sizeof(ui);
        ui.service = bytes_from_cstr("app.ui");
        ui.method = bytes_from_cstr("register_card");
        ui.payload = bytes_from_cstr("id=fixture.card\ntitle=Fixture Card\ncommand=fixture.greet");
        ui.release = on_resource_release;
        ui.user_data = (uintptr_t)202;
        if (st->host.invoke_host(st->host.host_handle, &ui) == NSGO_NATIVEEXT_OK) {
            st->ui_handle = ui.out_handle;
        }
    }
    return NSGO_NATIVEEXT_OK;
}

static nsgo_nativeext_status_t fixture_deactivate(nsgo_nativeext_handle_t instance) {
    fixture_state *st = lookup_state(instance);
    if (!st) {
        return NSGO_NATIVEEXT_ERR_INVALID_HANDLE;
    }
    st->deactivate_count++;
    return NSGO_NATIVEEXT_OK;
}

static nsgo_nativeext_status_t fixture_destroy(nsgo_nativeext_handle_t instance) {
    fixture_state *st = lookup_state(instance);
    if (!st) {
        return NSGO_NATIVEEXT_ERR_INVALID_HANDLE;
    }
    st->destroy_count++;
    return NSGO_NATIVEEXT_OK;
}

static int eq_bytes(const nsgo_nativeext_bytes_v1 *b, const char *s) {
    size_t n = strlen(s);
    return b && b->len == (uint64_t)n && (n == 0 || memcmp(b->ptr, s, n) == 0);
}

static nsgo_nativeext_status_t fixture_invoke(
    nsgo_nativeext_handle_t instance,
    const nsgo_nativeext_bytes_v1 *method,
    const nsgo_nativeext_bytes_v1 *input,
    nsgo_nativeext_buffer_v1 *output
) {
    fixture_state *st = lookup_state(instance);
    if (!st) {
        return NSGO_NATIVEEXT_ERR_INVALID_HANDLE;
    }
    if (eq_bytes(method, "stats")) {
        char buf[256];
        int n = snprintf(
            buf, sizeof(buf),
            "init=%d;act=%d;deact=%d;dest=%d;ok=%d;cancel=%d;disp=%d;rel=%d;tag=%llu;cfg=%s",
            st->init_count, st->activate_count, st->deactivate_count, st->destroy_count,
            st->task_ok_count, st->task_cancelled_count, st->task_disposed_count,
            st->release_count, (unsigned long long)st->last_release_tag, st->config
        );
        return write_buf(output, buf, n > 0 ? (uint64_t)n : 0);
    }
    if (eq_bytes(method, "big_response")) {
        /* 10000 bytes, larger than the initial 4096-byte buffer to test ERR_BUFFER_TOO_SMALL retry. */
        uint64_t need = 10000;
        if (!output || !output->ptr || output->cap < need) {
            if (output) {
                output->len = need;
            }
            return NSGO_NATIVEEXT_ERR_BUFFER_TOO_SMALL;
        }
        memset(output->ptr, 'X', (size_t)need);
        output->len = need;
        return NSGO_NATIVEEXT_OK;
    }
    if (eq_bytes(method, "post_task")) {
        uint64_t tid = 0;
        uintptr_t tag = (input && input->len > 0 && input->ptr[0] == 'E') ? (uintptr_t)0xBEEFu : (uintptr_t)0x1234u;
        nsgo_nativeext_status_t s = st->host.post_engine(st->host.host_handle, on_posted_task, tag, &tid);
        if (s != NSGO_NATIVEEXT_OK) {
            return s;
        }
        char buf[32];
        int n = snprintf(buf, sizeof(buf), "%llu", (unsigned long long)tid);
        return write_buf(output, buf, n > 0 ? (uint64_t)n : 0);
    }
    if (eq_bytes(method, "cancel_task")) {
        if (!input || !input->ptr || input->len == 0) {
            return NSGO_NATIVEEXT_ERR_INVALID_ARG;
        }
        char tmp[32];
        uint64_t n = input->len < sizeof(tmp) - 1 ? input->len : sizeof(tmp) - 1;
        memcpy(tmp, input->ptr, (size_t)n);
        tmp[n] = '\0';
        uint64_t tid = strtoull(tmp, NULL, 10);
        return st->host.cancel_task(st->host.host_handle, tid);
    }
    if (eq_bytes(method, "variant")) {
#ifdef NSGO_FIXTURE_ALT
        const char *v = "alt";
#else
        const char *v = "v1";
#endif
        return write_buf(output, v, (uint64_t)strlen(v));
    }
    if (eq_bytes(method, "bg_post")) {
        /* Spawn a background OS thread that posts an engine task and logs, then join it.
           Because post_engine and log are non-blocking, joining here cannot deadlock. */
        return spawn_bg(instance, 1, 0, 0, 1, 1);
    }
    if (eq_bytes(method, "bg_invoke_detached")) {
        /* Spawn a detached background OS thread that performs an engine-bound invoke_host. */
        return spawn_bg(instance, 0, 1, 0, 0, 0);
    }
    if (eq_bytes(method, "bg_invoke_deadlock")) {
        /* Spawn a background OS thread that performs a synchronous engine-bound
           invoke_host while the engine callback joins it, reproducing a wait cycle. */
        nsgo_nativeext_status_t s = spawn_bg(instance, 0, 1, 0, 0, 1);
        if (s != NSGO_NATIVEEXT_OK) {
            return s;
        }
        return st->bg_invoke_status;
    }
    if (eq_bytes(method, "bg_invoke_async")) {
        /* Spawn a background OS thread that performs an async engine-bound
           invoke_host while the engine callback joins it; must return immediately
           without deadlocking. */
        nsgo_nativeext_status_t s = spawn_bg(instance, 0, 0, 1, 0, 1);
        if (s != NSGO_NATIVEEXT_OK) {
            return s;
        }
        return st->bg_invoke_status;
    }
    if (eq_bytes(method, "bg_invoke_async_with_output")) {
        uint8_t out_bytes[16];
        nsgo_nativeext_buffer_v1 out;
        out.ptr = out_bytes;
        out.cap = sizeof(out_bytes);
        out.len = 0;
        nsgo_nativeext_invoke_v1 req;
        memset(&req, 0, sizeof(req));
        req.struct_size = (uint32_t)sizeof(req);
        req.flags = NSGO_NATIVEEXT_INVOKE_ASYNC;
        req.service = bytes_from_cstr("test.engine");
        req.method = bytes_from_cstr("echo");
        req.payload = bytes_from_cstr("bad");
        req.output = &out;
        return st->host.invoke_host(st->host.host_handle, &req);
    }
    if (eq_bytes(method, "bg_status")) {
        char buf[256];
        int n = snprintf(
            buf, sizeof(buf),
            "log=%d;post=%d;ts=%d;inv=%d;reply=%s",
            (int)st->bg_log_status, (int)st->bg_post_status,
            (int)st->bg_threadsafe_status, (int)st->bg_invoke_status,
            st->bg_invoke_reply
        );
        return write_buf(output, buf, n > 0 ? (uint64_t)n : 0);
    }
    if (eq_bytes(method, "create_resource")) {
        nsgo_nativeext_handle_t h = NSGO_NATIVEEXT_INVALID_HANDLE;
        uintptr_t tag = (uintptr_t)(st->res_count + 1) * 10u;
        nsgo_nativeext_status_t s = st->host.create_resource(st->host.host_handle, 1, on_resource_release, tag, &h);
        if (s != NSGO_NATIVEEXT_OK) {
            return s;
        }
        if (st->res_count < 4) {
            st->res_handles[st->res_count++] = h;
        }
        char buf[32];
        int n = snprintf(buf, sizeof(buf), "%llu", (unsigned long long)h);
        return write_buf(output, buf, n > 0 ? (uint64_t)n : 0);
    }
    if (eq_bytes(method, "release_handle")) {
        if (!input || !input->ptr || input->len == 0) {
            return NSGO_NATIVEEXT_ERR_INVALID_ARG;
        }
        char tmp[32];
        uint64_t n = input->len < sizeof(tmp) - 1 ? input->len : sizeof(tmp) - 1;
        memcpy(tmp, input->ptr, (size_t)n);
        tmp[n] = '\0';
        uint64_t h = strtoull(tmp, NULL, 10);
        return st->host.release_handle(st->host.host_handle, h);
    }
    if (eq_bytes(method, "call_host_error")) {
        nsgo_nativeext_invoke_v1 req;
        memset(&req, 0, sizeof(req));
        req.struct_size = (uint32_t)sizeof(req);
        req.service = bytes_from_cstr("test.errors");
        req.method = input ? *input : bytes_from_cstr("missing");
        return st->host.invoke_host(st->host.host_handle, &req);
    }
    if (eq_bytes(method, "try_log")) {
        const char *msg = "probe";
        return st->host.log(st->host.host_handle, NSGO_NATIVEEXT_LOG_DEBUG, (const uint8_t *)msg, 5);
    }
    return NSGO_NATIVEEXT_ERR_NOT_FOUND;
}

static void fill_standard_descriptor(nsgo_nativeext_descriptor_v1 *out, uint32_t flags, uint64_t req_caps, uint64_t opt_caps) {
    out->struct_size = (uint32_t)sizeof(*out);
    out->abi_major = NSGO_NATIVEEXT_ABI_MAJOR;
    out->abi_minor = NSGO_NATIVEEXT_ABI_MINOR;
    out->flags = flags;
    out->required_capabilities = req_caps;
    out->optional_capabilities = opt_caps;
    out->id = bytes_from_cstr("com.nsgo.test.fixture");
    out->name = bytes_from_cstr("Fixture Extension");
#ifdef NSGO_FIXTURE_ALT
    out->version = bytes_from_cstr("2.0.0");
#else
    out->version = bytes_from_cstr("1.0.0");
#endif
    out->initialize = fixture_init;
    out->activate = fixture_activate;
    out->deactivate = fixture_deactivate;
    out->destroy = fixture_destroy;
    out->invoke = fixture_invoke;
}

NSGO_NATIVEEXT_EXPORT nsgo_nativeext_status_t nsgo_nativeext_entry_v1(
    const nsgo_nativeext_handshake_v1 *handshake,
    nsgo_nativeext_descriptor_v1 *out
) {
    if (!handshake || !out || handshake->struct_size < sizeof(*handshake) || out->struct_size < sizeof(*out)) {
        return NSGO_NATIVEEXT_ERR_ABI_MISMATCH;
    }
    fill_standard_descriptor(
        out,
        NSGO_NATIVEEXT_FLAG_NONE,
        NSGO_NATIVEEXT_CAP_LOG,
        NSGO_NATIVEEXT_CAP_ENGINE_POST | NSGO_NATIVEEXT_CAP_HOST_SERVICE | NSGO_NATIVEEXT_CAP_RESOURCES
    );
    return NSGO_NATIVEEXT_OK;
}

NSGO_NATIVEEXT_EXPORT nsgo_nativeext_status_t nsgo_test_entry_safe_unload(
    const nsgo_nativeext_handshake_v1 *handshake,
    nsgo_nativeext_descriptor_v1 *out
) {
    if (!handshake || !out || handshake->struct_size < sizeof(*handshake) || out->struct_size < sizeof(*out)) {
        return NSGO_NATIVEEXT_ERR_ABI_MISMATCH;
    }
    fill_standard_descriptor(
        out,
        NSGO_NATIVEEXT_FLAG_SAFE_UNLOAD,
        NSGO_NATIVEEXT_CAP_LOG,
        NSGO_NATIVEEXT_CAP_ENGINE_POST | NSGO_NATIVEEXT_CAP_HOST_SERVICE | NSGO_NATIVEEXT_CAP_RESOURCES
    );
    return NSGO_NATIVEEXT_OK;
}

NSGO_NATIVEEXT_EXPORT nsgo_nativeext_status_t nsgo_test_entry_bad_major(
    const nsgo_nativeext_handshake_v1 *handshake,
    nsgo_nativeext_descriptor_v1 *out
) {
    (void)handshake;
    fill_standard_descriptor(out, NSGO_NATIVEEXT_FLAG_SAFE_UNLOAD, NSGO_NATIVEEXT_CAP_NONE, NSGO_NATIVEEXT_CAP_NONE);
    out->abi_major = 2;
    return NSGO_NATIVEEXT_OK;
}

NSGO_NATIVEEXT_EXPORT nsgo_nativeext_status_t nsgo_test_entry_bad_minor(
    const nsgo_nativeext_handshake_v1 *handshake,
    nsgo_nativeext_descriptor_v1 *out
) {
    (void)handshake;
    fill_standard_descriptor(out, NSGO_NATIVEEXT_FLAG_SAFE_UNLOAD, NSGO_NATIVEEXT_CAP_NONE, NSGO_NATIVEEXT_CAP_NONE);
    out->abi_minor = 99;
    return NSGO_NATIVEEXT_OK;
}

NSGO_NATIVEEXT_EXPORT nsgo_nativeext_status_t nsgo_test_entry_small_struct(
    const nsgo_nativeext_handshake_v1 *handshake,
    nsgo_nativeext_descriptor_v1 *out
) {
    (void)handshake;
    fill_standard_descriptor(out, NSGO_NATIVEEXT_FLAG_SAFE_UNLOAD, NSGO_NATIVEEXT_CAP_NONE, NSGO_NATIVEEXT_CAP_NONE);
    out->struct_size = 16;
    return NSGO_NATIVEEXT_OK;
}

NSGO_NATIVEEXT_EXPORT nsgo_nativeext_status_t nsgo_test_entry_reject_handshake(
    const nsgo_nativeext_handshake_v1 *handshake,
    nsgo_nativeext_descriptor_v1 *out
) {
    (void)handshake;
    out->abi_major = 1;
    out->abi_minor = 5;
    return NSGO_NATIVEEXT_ERR_ABI_MISMATCH;
}

NSGO_NATIVEEXT_EXPORT nsgo_nativeext_status_t nsgo_test_entry_missing_id(
    const nsgo_nativeext_handshake_v1 *handshake,
    nsgo_nativeext_descriptor_v1 *out
) {
    (void)handshake;
    fill_standard_descriptor(out, NSGO_NATIVEEXT_FLAG_SAFE_UNLOAD, NSGO_NATIVEEXT_CAP_NONE, NSGO_NATIVEEXT_CAP_NONE);
    out->id = bytes_from_cstr("");
    return NSGO_NATIVEEXT_OK;
}

NSGO_NATIVEEXT_EXPORT nsgo_nativeext_status_t nsgo_test_entry_extra_cap(
    const nsgo_nativeext_handshake_v1 *handshake,
    nsgo_nativeext_descriptor_v1 *out
) {
    (void)handshake;
    fill_standard_descriptor(out, NSGO_NATIVEEXT_FLAG_SAFE_UNLOAD, NSGO_NATIVEEXT_CAP_LOG | NSGO_NATIVEEXT_CAP_HOST_SERVICE, NSGO_NATIVEEXT_CAP_NONE);
    return NSGO_NATIVEEXT_OK;
}

/* Exports sizeof/offsetof measurements for Go ABI layout parity checks. */
NSGO_NATIVEEXT_EXPORT int32_t nsgo_test_layout(uint64_t *out, uint64_t count) {
    if (!out || count < 16) {
        return NSGO_NATIVEEXT_ERR_INVALID_ARG;
    }
    out[0]  = (uint64_t)sizeof(nsgo_nativeext_bytes_v1);
    out[1]  = (uint64_t)sizeof(nsgo_nativeext_buffer_v1);
    out[2]  = (uint64_t)sizeof(nsgo_nativeext_invoke_v1);
    out[3]  = (uint64_t)sizeof(nsgo_nativeext_handshake_v1);
    out[4]  = (uint64_t)sizeof(nsgo_nativeext_host_v1);
    out[5]  = (uint64_t)sizeof(nsgo_nativeext_descriptor_v1);
    out[6]  = (uint64_t)offsetof(nsgo_nativeext_invoke_v1, callback);
    out[7]  = (uint64_t)offsetof(nsgo_nativeext_invoke_v1, out_handle);
    out[8]  = (uint64_t)offsetof(nsgo_nativeext_invoke_v1, output);
    out[9]  = (uint64_t)offsetof(nsgo_nativeext_host_v1, host_handle);
    out[10] = (uint64_t)offsetof(nsgo_nativeext_host_v1, log);
    out[11] = (uint64_t)offsetof(nsgo_nativeext_host_v1, release_handle);
    out[12] = (uint64_t)offsetof(nsgo_nativeext_descriptor_v1, id);
    out[13] = (uint64_t)offsetof(nsgo_nativeext_descriptor_v1, initialize);
    out[14] = (uint64_t)offsetof(nsgo_nativeext_descriptor_v1, invoke);
    out[15] = (uint64_t)offsetof(nsgo_nativeext_handshake_v1, host_capabilities);
    return NSGO_NATIVEEXT_OK;
}

/* Test hook: invokes saved host->log and host->post_engine on the most recent
   instance after Close() to verify invalidated handles fail safely. */
NSGO_NATIVEEXT_EXPORT int32_t nsgo_test_stale_host_call(uint64_t slot, int32_t *out_post_status) {
    fixture_state *st = lookup_state(slot);
    if (!st) {
        return NSGO_NATIVEEXT_ERR_INVALID_ARG;
    }
    const char *msg = "stale";
    nsgo_nativeext_status_t log_s = st->host.log(st->host.host_handle, NSGO_NATIVEEXT_LOG_INFO, (const uint8_t *)msg, 5);
    if (out_post_status) {
        uint64_t tid = 0;
        *out_post_status = st->host.post_engine(st->host.host_handle, on_posted_task, 0, &tid);
    }
    return log_s;
}

/* Test hook: reads post-destroy counters for the given slot while resident. */
NSGO_NATIVEEXT_EXPORT int32_t nsgo_test_counters(uint64_t slot, int32_t *out_counts, uint64_t n) {
    fixture_state *st = lookup_state(slot);
    if (!st || !out_counts || n < 8) {
        return NSGO_NATIVEEXT_ERR_INVALID_ARG;
    }
    out_counts[0] = st->init_count;
    out_counts[1] = st->activate_count;
    out_counts[2] = st->deactivate_count;
    out_counts[3] = st->destroy_count;
    out_counts[4] = st->task_ok_count;
    out_counts[5] = st->task_cancelled_count;
    out_counts[6] = st->task_disposed_count;
    out_counts[7] = st->release_count;
    return NSGO_NATIVEEXT_OK;
}
