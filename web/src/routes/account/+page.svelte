<script lang="ts">
    import type {PageProps} from './$types';

    let {data, form}: PageProps = $props();
</script>

<svelte:head>
    <link rel="preconnect" href="https://challenges.cloudflare.com"/>
    <script
            src="https://challenges.cloudflare.com/turnstile/v0/api.js"
            async
            defer
    ></script>
</svelte:head>
<h1>Account Login</h1>
{#if form?.success == false}
    <p class="alert-box--error">Error: {(form ?? "Uncaught error")?.error}</p>
{/if}
{#if form?.success == true}
    <p class="alert-box--success">Account registration successful. Please log in.</p>
{/if}

{#snippet cf_turnstile()}
<!--    <div class="cf-turnstile" data-sitekey="0x4AAAAAAEiM0yvzhy6bbt6X" data-appearance="always"></div>-->
    <div class="cf-turnstile" data-sitekey="1x00000000000000000000AA" data-appearance="always"></div>
    <noscript>JavaScript is required to show a Turnstile challenge.</noscript>
{/snippet}

<form method="POST" action="?/login">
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
    <button type="submit">Submit</button>
</form>

<h1>Account Registration</h1>
<form method="post" action="?/register">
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
    <button type="submit">Submit</button>
</form>