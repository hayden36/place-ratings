<script lang="ts">
    import type {PageProps} from './$types';
    import {TURNSTILE_SITEKEY} from "$app/env/public"

    let {form}: PageProps = $props();
    let disabled = $state(true)

    $effect(() => {
        turnstile.render("#widget-container", {
            sitekey: TURNSTILE_SITEKEY,
            appearance: "always",
            callback: function () {
                disabled = false
            },
        });

    })
</script>
<script lang="ts" module>
    declare const turnstile: any
</script>
<svelte:head>
    <link rel="preconnect" href="https://challenges.cloudflare.com"/>
    <script src="https://challenges.cloudflare.com/turnstile/v0/api.js?render=explicit"></script>

</svelte:head>
<h1>Authentication</h1>
{#if form?.success == false}
    <p class="alert-box--error">Error: {(form ?? "Unknown error")?.error}</p>
{/if}
{#if form?.success == true}
    <p class="alert-box--success">Account registration successful. Please log in.</p>
{/if}

{#snippet cf_turnstile()}
    <div class="cf-turnstile" id="widget-container" data-appearance="always"></div>
    <noscript>JavaScript is required to show a Turnstile challenge.</noscript>
{/snippet}

<form method="POST">
    <p>
        <label for="username">Username:</label>
        <input type="text" required autocomplete="username" id="username" name="username"/>
    </p>
    <p>
        <label for="password">Password:</label>
        <input type="password" required maxlength="72" minlength="1" autocomplete="current-password" id="password"
               name="password"/>
    </p>
    {@render cf_turnstile()}
    <button {disabled} formaction="?/login" type="submit">Login</button>
    <button {disabled} formaction="/?register" type="submit">Register</button>
</form>
