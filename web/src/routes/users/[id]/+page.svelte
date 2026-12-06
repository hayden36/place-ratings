<script lang="ts">
    import type {PageProps} from './$types';

    let {data}: PageProps = $props();
</script>
<svelte:head>
    <title>{data.user.username}'s account</title>
</svelte:head>
<h1>User #{data.user.user_id}</h1>
<p>{data.user.username}</p>
<p>more info coming soon!</p>
<details>
    <summary>raw json</summary>
    <p>user: {JSON.stringify(data.user)}</p>
</details>