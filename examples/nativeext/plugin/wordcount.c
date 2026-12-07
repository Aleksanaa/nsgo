/*
 * Minimal desktop native extension example implementing NSGo's ABI v1.
 *
 * Demonstrates registering:
 *   1. A host-defined command ("wordcount.analyze") backed by a C callback.
 *   2. A declarative UI panel contribution ("wordcount.panel") rendered and
 *      owned entirely by the NSGo host application.
 */

#include "nsgo_nativeext.h"

#include <stdint.h>
#include <stdio.h>
#include <string.h>

static nsgo_nativeext_bytes_v1 str_bytes(const char *s) {
    nsgo_nativeext_bytes_v1 b;
    b.ptr = (const uint8_t *)s;
    b.len = s ? (uint64_t)strlen(s) : 0;
    return b;
}

typedef struct wordcount_ext {
    nsgo_nativeext_host_v1 host;
    nsgo_nativeext_handle_t cmd_handle;
    nsgo_nativeext_handle_t panel_handle;
} wordcount_ext;

static wordcount_ext g_ext;

static nsgo_nativeext_status_t run_wordcount_command(
    nsgo_nativeext_handle_t ext_instance,
    nsgo_nativeext_handle_t resource_handle,
    const nsgo_nativeext_bytes_v1 *input,
    nsgo_nativeext_buffer_v1 *output,
    uintptr_t user_data
) {
    (void)ext_instance;
    (void)resource_handle;
    (void)user_data;

    uint64_t words = 0;
    uint64_t bytes = input ? input->len : 0;
    int in_word = 0;
    if (input && input->ptr) {
        for (uint64_t i = 0; i < input->len; i++) {
            uint8_t c = input->ptr[i];
            int is_space = (c == ' ' || c == '\t' || c == '\n' || c == '\r');
            if (!is_space && !in_word) {
                words++;
                in_word = 1;
            } else if (is_space) {
                in_word = 0;
            }
        }
    }

    char summary[96];
    int n = snprintf(summary, sizeof(summary), "%llu words, %llu bytes",
                     (unsigned long long)words, (unsigned long long)bytes);
    if (n < 0) {
        return NSGO_NATIVEEXT_ERR_INTERNAL;
    }
    uint64_t need = (uint64_t)n;
    if (!output || !output->ptr || output->cap < need) {
        if (output) {
            output->len = need;
        }
        return NSGO_NATIVEEXT_ERR_BUFFER_TOO_SMALL;
    }
    memcpy(output->ptr, summary, (size_t)need);
    output->len = need;
    return NSGO_NATIVEEXT_OK;
}

static nsgo_nativeext_status_t wordcount_init(
    const nsgo_nativeext_host_v1 *host,
    const nsgo_nativeext_bytes_v1 *config,
    nsgo_nativeext_handle_t *out_instance
) {
    (void)config;
    if (!host || !out_instance) {
        return NSGO_NATIVEEXT_ERR_INVALID_ARG;
    }
    memset(&g_ext, 0, sizeof(g_ext));
    g_ext.host = *host;
    *out_instance = 1;
    return NSGO_NATIVEEXT_OK;
}

static nsgo_nativeext_status_t wordcount_activate(nsgo_nativeext_handle_t instance) {
    (void)instance;

    nsgo_nativeext_invoke_v1 cmd;
    memset(&cmd, 0, sizeof(cmd));
    cmd.struct_size = (uint32_t)sizeof(cmd);
    cmd.service = str_bytes("app.commands");
    cmd.method = str_bytes("register");
    cmd.payload = str_bytes("id: wordcount.analyze\ntitle: Count Words\n");
    cmd.callback = run_wordcount_command;
    nsgo_nativeext_status_t st = g_ext.host.invoke_host(g_ext.host.host_handle, &cmd);
    if (st != NSGO_NATIVEEXT_OK) {
        return st;
    }
    g_ext.cmd_handle = cmd.out_handle;

    nsgo_nativeext_invoke_v1 panel;
    memset(&panel, 0, sizeof(panel));
    panel.struct_size = (uint32_t)sizeof(panel);
    panel.service = str_bytes("app.ui");
    panel.method = str_bytes("register_panel");
    panel.payload = str_bytes(
        "id: wordcount.panel\n"
        "title: Word Count\n"
        "description: Counts words and bytes in the active note.\n"
        "action_label: Count Words\n"
        "command_id: wordcount.analyze\n"
    );
    st = g_ext.host.invoke_host(g_ext.host.host_handle, &panel);
    if (st != NSGO_NATIVEEXT_OK) {
        return st;
    }
    g_ext.panel_handle = panel.out_handle;
    return NSGO_NATIVEEXT_OK;
}

static nsgo_nativeext_status_t wordcount_deactivate(nsgo_nativeext_handle_t instance) {
    (void)instance;
    /* Host automatically releases bound command and UI panel handles. */
    g_ext.cmd_handle = NSGO_NATIVEEXT_INVALID_HANDLE;
    g_ext.panel_handle = NSGO_NATIVEEXT_INVALID_HANDLE;
    return NSGO_NATIVEEXT_OK;
}

static nsgo_nativeext_status_t wordcount_destroy(nsgo_nativeext_handle_t instance) {
    (void)instance;
    return NSGO_NATIVEEXT_OK;
}

NSGO_NATIVEEXT_EXPORT nsgo_nativeext_status_t nsgo_nativeext_entry_v1(
    const nsgo_nativeext_handshake_v1 *handshake,
    nsgo_nativeext_descriptor_v1 *out
) {
    if (!handshake || !out || handshake->struct_size < sizeof(*handshake) || out->struct_size < sizeof(*out)) {
        return NSGO_NATIVEEXT_ERR_ABI_MISMATCH;
    }
    out->struct_size = (uint32_t)sizeof(*out);
    out->abi_major = NSGO_NATIVEEXT_ABI_MAJOR;
    out->abi_minor = NSGO_NATIVEEXT_ABI_MINOR;
    out->flags = NSGO_NATIVEEXT_FLAG_NONE;
    out->required_capabilities = NSGO_NATIVEEXT_CAP_HOST_SERVICE;
    out->optional_capabilities = NSGO_NATIVEEXT_CAP_LOG;
    out->id = str_bytes("com.nsgo.example.wordcount");
    out->name = str_bytes("Word Count");
    out->version = str_bytes("0.1.0");
    out->initialize = wordcount_init;
    out->activate = wordcount_activate;
    out->deactivate = wordcount_deactivate;
    out->destroy = wordcount_destroy;
    out->invoke = NULL;
    return NSGO_NATIVEEXT_OK;
}
