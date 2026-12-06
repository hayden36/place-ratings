<script lang="ts">
    import type {PageProps} from './$types';
    let {data}: PageProps = $props();
</script>
<svelte:head>
    <title>All Users</title>
</svelte:head>
<h1>Users</h1>
<h2>All Users</h2>
<ul>
    {#each data.users as user}
        <li>
            <p>
                <a href={`/users/${user.user_id}`}>
                    {user.username}
                </a>
            </p>
        </li>
    {/each}
</ul>
<details>
    <summary>raw json</summary>
    <p>users: {JSON.stringify(data.users)}</p>
</details>